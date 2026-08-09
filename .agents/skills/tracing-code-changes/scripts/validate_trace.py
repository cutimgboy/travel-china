#!/usr/bin/env python3
"""Validate Travel China task/result trace records without third-party packages."""

from __future__ import annotations

import argparse
import json
from pathlib import Path, PurePosixPath
import re
import subprocess
import sys
from typing import Any


SKILL_DIR = Path(__file__).resolve().parents[1]
TASK_SCHEMA_PATH = SKILL_DIR / "references" / "task.schema.json"
RESULT_SCHEMA_PATH = SKILL_DIR / "references" / "result.schema.json"
READ_FAILED = object()


def _matches_type(instance: object, expected: str) -> bool:
    checks = {
        "object": lambda value: isinstance(value, dict),
        "array": lambda value: isinstance(value, list),
        "string": lambda value: isinstance(value, str),
        "boolean": lambda value: isinstance(value, bool),
        "integer": lambda value: isinstance(value, int) and not isinstance(value, bool),
        "number": lambda value: isinstance(value, (int, float)) and not isinstance(value, bool),
        "null": lambda value: value is None,
    }
    return expected in checks and checks[expected](instance)


def validate_document(instance: object, schema: dict[str, Any], path: str = "$") -> list[str]:
    """Validate the JSON Schema keywords used by the bundled trace schemas."""
    errors: list[str] = []
    expected_type = schema.get("type")
    if expected_type is not None:
        expected_types = expected_type if isinstance(expected_type, list) else [expected_type]
        if not any(_matches_type(instance, item) for item in expected_types):
            errors.append(f"{path} must be {' or '.join(expected_types)}")
            return errors

    if "const" in schema and instance != schema["const"]:
        errors.append(f"{path} must equal {schema['const']!r}")
    if "enum" in schema and instance not in schema["enum"]:
        errors.append(f"{path} must be one of {schema['enum']!r}")

    if isinstance(instance, str):
        if "minLength" in schema and len(instance) < schema["minLength"]:
            errors.append(f"{path} must contain at least {schema['minLength']} character(s)")
        if "pattern" in schema and re.search(schema["pattern"], instance) is None:
            errors.append(f"{path} does not match {schema['pattern']!r}")

    if isinstance(instance, (int, float)) and not isinstance(instance, bool):
        if "minimum" in schema and instance < schema["minimum"]:
            errors.append(f"{path} must be at least {schema['minimum']}")

    if isinstance(instance, dict):
        properties = schema.get("properties", {})
        for key in schema.get("required", []):
            if key not in instance:
                errors.append(f"{path}.{key} is required")
        if schema.get("additionalProperties") is False:
            for key in instance:
                if key not in properties:
                    errors.append(f"{path}.{key} is not allowed")
        for key, value in instance.items():
            if key in properties:
                errors.extend(validate_document(value, properties[key], f"{path}.{key}"))

    if isinstance(instance, list):
        if "minItems" in schema and len(instance) < schema["minItems"]:
            errors.append(f"{path} must contain at least {schema['minItems']} item(s)")
        if schema.get("uniqueItems"):
            normalized = [json.dumps(item, ensure_ascii=False, sort_keys=True) for item in instance]
            if len(normalized) != len(set(normalized)):
                errors.append(f"{path} must contain unique items")
        if "items" in schema:
            for index, item in enumerate(instance):
                errors.extend(validate_document(item, schema["items"], f"{path}[{index}]"))

    return errors


def _read_json(path: Path) -> tuple[object, list[str]]:
    try:
        return json.loads(path.read_text(encoding="utf-8")), []
    except FileNotFoundError:
        return READ_FAILED, [f"missing {path.name}"]
    except json.JSONDecodeError as error:
        return READ_FAILED, [f"{path.name} is invalid JSON at line {error.lineno}: {error.msg}"]


def _duplicate_ids(items: list[dict[str, Any]], key: str, label: str) -> list[str]:
    values = [item.get(key) for item in items if isinstance(item.get(key), str)]
    return [f"duplicate {label} {value}" for value in sorted({item for item in values if values.count(item) > 1})]


def _safe_repo_path(value: str) -> bool:
    if not value or value.startswith("/") or "\\" in value:
        return False
    return ".." not in PurePosixPath(value).parts


def _cycle_error(steps: list[dict[str, Any]]) -> bool:
    graph = {
        step["id"]: [dependency for dependency in step.get("dependsOn", []) if isinstance(dependency, str)]
        for step in steps
        if isinstance(step.get("id"), str)
    }
    visiting: set[str] = set()
    visited: set[str] = set()

    def visit(step_id: str) -> bool:
        if step_id in visiting:
            return True
        if step_id in visited:
            return False
        visiting.add(step_id)
        for dependency in graph.get(step_id, []):
            if dependency in graph and visit(dependency):
                return True
        visiting.remove(step_id)
        visited.add(step_id)
        return False

    return any(visit(step_id) for step_id in graph)


def _semantic_task_errors(task: dict[str, Any], trace_dir: Path, repo_root: Path | None) -> list[str]:
    errors: list[str] = []
    effort_id = task.get("effortId")
    task_id = task.get("taskId")
    trace_id = task.get("traceId")
    if isinstance(effort_id, str) and isinstance(task_id, str):
        expected_trace_id = f"{effort_id}/{task_id}"
        if trace_id != expected_trace_id:
            errors.append(f"traceId must equal {expected_trace_id}")
        if trace_dir.name != task_id or trace_dir.parent.name != effort_id:
            errors.append("trace directory must end with <effortId>/<taskId>")

    source = task.get("source") if isinstance(task.get("source"), dict) else {}
    source_paths = [source.get("spec"), source.get("map"), source.get("ticket")]
    source_paths.extend(source.get("references", []) if isinstance(source.get("references"), list) else [])
    requirements = [item for item in task.get("requirements", []) if isinstance(item, dict)]
    for requirement in requirements:
        source_paths.extend(requirement.get("sourceRefs", []) if isinstance(requirement.get("sourceRefs"), list) else [])
    for value in source_paths:
        if isinstance(value, str):
            if not _safe_repo_path(value):
                errors.append(f"unsafe repository path {value}")
            elif repo_root is not None and not (repo_root / value).exists():
                errors.append(f"source path does not exist: {value}")

    acceptance = [item for item in task.get("acceptanceCriteria", []) if isinstance(item, dict)]
    steps = [item for item in task.get("plan", {}).get("steps", []) if isinstance(item, dict)] if isinstance(task.get("plan"), dict) else []
    errors.extend(_duplicate_ids(requirements, "id", "requirement ID"))
    errors.extend(_duplicate_ids(acceptance, "id", "acceptance ID"))
    errors.extend(_duplicate_ids(steps, "id", "step ID"))

    requirement_ids = {item.get("id") for item in requirements}
    acceptance_ids = {item.get("id") for item in acceptance}
    step_ids = {item.get("id") for item in steps}
    covered_acceptance: set[str] = set()
    for requirement in requirements:
        for acceptance_id in requirement.get("acceptanceIds", []):
            if acceptance_id not in acceptance_ids:
                errors.append(f"{requirement.get('id')} references unknown acceptance {acceptance_id}")
    for step in steps:
        for dependency in step.get("dependsOn", []):
            if dependency not in step_ids:
                errors.append(f"{step.get('id')} references unknown dependency {dependency}")
        for requirement_id in step.get("requirementIds", []):
            if requirement_id not in requirement_ids:
                errors.append(f"{step.get('id')} references unknown requirement {requirement_id}")
        for acceptance_id in step.get("acceptanceIds", []):
            covered_acceptance.add(acceptance_id)
            if acceptance_id not in acceptance_ids:
                errors.append(f"{step.get('id')} references unknown acceptance {acceptance_id}")
    for acceptance_id in sorted(item for item in acceptance_ids if isinstance(item, str)):
        if acceptance_id not in covered_acceptance:
            errors.append(f"acceptance {acceptance_id} is not covered by a plan step")
    if _cycle_error(steps):
        errors.append("plan contains a step dependency cycle")

    approval = task.get("approval") if isinstance(task.get("approval"), dict) else {}
    if task.get("status") == "needs-input" and approval.get("status") != "needs-input":
        errors.append("needs-input task requires approval.status needs-input")
    if approval.get("status") == "needs-input" and task.get("status") != "needs-input":
        errors.append("approval.status needs-input requires task status needs-input")
    if task.get("status") == "closed":
        if not (trace_dir / "result.json").is_file():
            errors.append("closed task requires result.json")
        if any(step.get("status") not in {"completed", "skipped"} for step in steps):
            errors.append("closed task requires every plan step to be completed or skipped")
        timestamps = task.get("timestamps") if isinstance(task.get("timestamps"), dict) else {}
        if timestamps.get("closedAt") is None:
            errors.append("closed task requires timestamps.closedAt")
    return errors


def _referenced_evidence(result: dict[str, Any]) -> list[tuple[str, str]]:
    references: list[tuple[str, str]] = []
    for section in ("requirementResults", "acceptanceResults"):
        for item in result.get(section, []):
            if isinstance(item, dict):
                references.extend((section, ref) for ref in item.get("evidenceRefs", []))
    validation = result.get("validation") if isinstance(result.get("validation"), dict) else {}
    for check in validation.get("checks", []):
        if isinstance(check, dict):
            references.extend(("validation.checks", ref) for ref in check.get("evidenceRefs", []))
    return references


def _semantic_result_errors(
    task: dict[str, Any],
    result: dict[str, Any],
    repo_root: Path | None,
) -> list[str]:
    errors: list[str] = []
    for field in ("traceId", "effortId", "taskId", "title"):
        if result.get(field) != task.get(field):
            errors.append(f"result.{field} must match task.{field}")

    requirements = [item for item in task.get("requirements", []) if isinstance(item, dict)]
    acceptance = [item for item in task.get("acceptanceCriteria", []) if isinstance(item, dict)]
    requirement_ids = {item.get("id") for item in requirements}
    acceptance_ids = {item.get("id") for item in acceptance}
    acceptance_by_id = {item.get("id"): item for item in acceptance}
    required_acceptance = {item.get("id") for item in acceptance if item.get("required") is True}
    requirement_results = [item for item in result.get("requirementResults", []) if isinstance(item, dict)]
    acceptance_results = [item for item in result.get("acceptanceResults", []) if isinstance(item, dict)]
    errors.extend(_duplicate_ids(requirement_results, "requirementId", "requirement result"))
    errors.extend(_duplicate_ids(acceptance_results, "acceptanceId", "acceptance result"))
    result_requirement_ids = {item.get("requirementId") for item in requirement_results}
    result_acceptance_ids = {item.get("acceptanceId") for item in acceptance_results}
    if result_requirement_ids != requirement_ids:
        errors.append("requirementResults must cover exactly every task requirement")
    if result_acceptance_ids != acceptance_ids:
        errors.append("acceptanceResults must cover exactly every task acceptance criterion")

    if result.get("outcome") == "completed":
        acceptance_status = {item.get("acceptanceId"): item.get("status") for item in acceptance_results}
        requirement_status = {item.get("requirementId"): item.get("status") for item in requirement_results}
        if any(acceptance_status.get(item) != "passed" for item in required_acceptance):
            errors.append("completed result requires every required acceptance criterion to pass")
        if any(requirement_status.get(item) != "satisfied" for item in requirement_ids):
            errors.append("completed result requires every requirement to be satisfied")
        if result.get("validation", {}).get("status") != "passed":
            errors.append("completed result requires validation.status passed")

    evidence = [item for item in result.get("evidence", []) if isinstance(item, dict)]
    errors.extend(_duplicate_ids(evidence, "id", "evidence ID"))
    evidence_ids = {item.get("id") for item in evidence}
    for section, evidence_id in _referenced_evidence(result):
        if evidence_id not in evidence_ids:
            errors.append(f"{section} references unknown evidence {evidence_id}")
    evidence_prefix = f".trace/{task.get('traceId')}/evidence/"
    for item in evidence:
        evidence_id = item.get("id")
        evidence_type = item.get("type")
        reference = item.get("ref")
        if not isinstance(reference, str):
            continue
        if evidence_type == "git-commit":
            if re.fullmatch(r"git:[0-9a-f]{40}", reference) is None:
                errors.append(f"{evidence_id} git-commit evidence must use git:<40-character-sha>")
        elif evidence_type == "inspection":
            if re.fullmatch(r"inspection:[a-z0-9]+(?:-[a-z0-9]+)*", reference) is None:
                errors.append(f"{evidence_id} inspection evidence must use inspection:<kebab-case-id>")
        elif not _safe_repo_path(reference) or not reference.startswith(evidence_prefix):
            errors.append(
                f"{evidence_id} {evidence_type} evidence must use a safe path under {evidence_prefix}"
            )
        elif repo_root is not None and not (repo_root / reference).is_file():
            errors.append(f"evidence file does not exist: {reference}")

    changes = result.get("changes") if isinstance(result.get("changes"), dict) else {}
    for file_change in changes.get("files", []):
        if not isinstance(file_change, dict):
            continue
        path = file_change.get("path")
        if isinstance(path, str) and not _safe_repo_path(path):
            errors.append(f"unsafe changed file path {path}")
        for requirement_id in file_change.get("requirementIds", []):
            if requirement_id not in requirement_ids:
                errors.append(f"changed file {path} references unknown requirement {requirement_id}")

    validation = result.get("validation") if isinstance(result.get("validation"), dict) else {}
    checks = [item for item in validation.get("checks", []) if isinstance(item, dict)]
    errors.extend(_duplicate_ids(checks, "id", "validation check ID"))
    checks_by_acceptance: dict[str, list[dict[str, Any]]] = {}
    for check in checks:
        for acceptance_id in check.get("acceptanceIds", []):
            checks_by_acceptance.setdefault(acceptance_id, []).append(check)
            if acceptance_id not in acceptance_ids:
                errors.append(f"{check.get('id')} references unknown acceptance {acceptance_id}")
                continue
            criterion = acceptance_by_id[acceptance_id]
            verification = criterion.get("verification") if isinstance(criterion.get("verification"), dict) else {}
            if verification.get("method") == "automated" and check.get("command") != verification.get("command"):
                errors.append(
                    f"{check.get('id')} must use the declared command for automated acceptance {acceptance_id}"
                )
        command = check.get("command")
        status = check.get("status")
        exit_code = check.get("exitCode")
        if command is not None and status == "passed" and exit_code != 0:
            errors.append(f"{check.get('id')} passed command requires exitCode 0")
        if command is not None and status == "failed" and (not isinstance(exit_code, int) or exit_code <= 0):
            errors.append(f"{check.get('id')} failed command requires a positive exitCode")
        if status in {"not-run", "blocked"} and exit_code is not None:
            errors.append(f"{check.get('id')} {status} check requires exitCode null")
        if command is None and exit_code is not None:
            errors.append(f"{check.get('id')} check without a command requires exitCode null")
    for acceptance_id in sorted(item for item in required_acceptance if isinstance(item, str)):
        if result.get("outcome") == "completed" and not checks_by_acceptance.get(acceptance_id):
            errors.append(f"required acceptance {acceptance_id} is not covered by a validation check")
    expected_check_status = {
        "passed": "passed",
        "failed": "failed",
        "not-run": "not-run",
        "blocked": "blocked",
    }
    for acceptance_result in acceptance_results:
        acceptance_id = acceptance_result.get("acceptanceId")
        expected_status = expected_check_status.get(acceptance_result.get("status"))
        mapped_checks = checks_by_acceptance.get(acceptance_id, [])
        if expected_status is not None and not any(check.get("status") == expected_status for check in mapped_checks):
            errors.append(
                f"acceptance result {acceptance_id} status {acceptance_result.get('status')} "
                f"requires a mapped {expected_status} validation check"
            )
    if validation.get("status") == "passed" and any(check.get("status") != "passed" for check in checks):
        errors.append("validation.status passed requires every validation check to pass")

    provenance = result.get("provenance") if isinstance(result.get("provenance"), dict) else {}
    execution = task.get("execution") if isinstance(task.get("execution"), dict) else {}
    if provenance.get("baseCommit") != execution.get("baseCommit"):
        errors.append("result provenance.baseCommit must match task execution.baseCommit")
    commits = [item for item in changes.get("commits", []) if isinstance(item, dict)]
    if commits and provenance.get("implementationHead") != commits[-1].get("sha"):
        errors.append("provenance.implementationHead must equal the last implementation commit")
    return errors


def _git(repo_root: Path, *args: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["git", *args],
        cwd=repo_root,
        check=False,
        capture_output=True,
        text=True,
    )


def _git_errors(task: dict[str, Any], result: dict[str, Any], repo_root: Path) -> list[str]:
    errors: list[str] = []
    trace_id = task.get("traceId")
    changes = result.get("changes") if isinstance(result.get("changes"), dict) else {}
    commits = [item for item in changes.get("commits", []) if isinstance(item, dict)]
    for commit in commits:
        sha = commit.get("sha")
        if not isinstance(sha, str) or _git(repo_root, "cat-file", "-e", f"{sha}^{{commit}}").returncode != 0:
            errors.append(f"implementation commit does not exist: {sha}")
            continue
        message = _git(repo_root, "show", "-s", "--format=%B", sha).stdout
        trailer = re.compile(rf"(?m)^Task-ID: {re.escape(str(trace_id))}\s*$")
        if trailer.search(message) is None:
            errors.append(f"commit {sha} is missing trailer Task-ID: {trace_id}")

    provenance = result.get("provenance") if isinstance(result.get("provenance"), dict) else {}
    base_commit = provenance.get("baseCommit")
    implementation_head = provenance.get("implementationHead")
    for label, sha in (("baseCommit", base_commit), ("implementationHead", implementation_head)):
        if not isinstance(sha, str) or _git(repo_root, "cat-file", "-e", f"{sha}^{{commit}}").returncode != 0:
            errors.append(f"provenance.{label} does not identify a commit: {sha}")
    if errors or not isinstance(base_commit, str) or not isinstance(implementation_head, str):
        return errors

    expected_commits = _git(repo_root, "rev-list", "--reverse", f"{base_commit}..{implementation_head}")
    if expected_commits.returncode != 0:
        errors.append("unable to enumerate the implementation commit range")
        return errors
    expected_shas = [line for line in expected_commits.stdout.splitlines() if line]
    recorded_shas = [item.get("sha") for item in commits]
    if recorded_shas != expected_shas:
        errors.append("changes.commits must exactly match the implementation commit range")

    changed = _git(repo_root, "diff", "--name-only", base_commit, implementation_head)
    if changed.returncode == 0:
        actual_paths = {
            path for path in changed.stdout.splitlines()
            if path and not path.startswith((".trace/", ".scratch/"))
        }
        recorded_paths = {item.get("path") for item in changes.get("files", []) if isinstance(item, dict)}
        for path in sorted(actual_paths - recorded_paths):
            errors.append(f"implementation file is missing from changes.files: {path}")
    else:
        errors.append("unable to enumerate files in the implementation commit range")
    return errors


def validate_trace_directory(
    trace_dir: Path | str,
    repo_root: Path | str | None = None,
    check_git: bool = False,
) -> list[str]:
    """Validate files, cross-document semantics, repository paths, and optional Git evidence."""
    directory = Path(trace_dir).resolve()
    root = Path(repo_root).resolve() if repo_root is not None else None
    task_value, errors = _read_json(directory / "task.json")
    if task_value is READ_FAILED:
        return sorted(errors)
    task_schema = json.loads(TASK_SCHEMA_PATH.read_text(encoding="utf-8"))
    errors.extend(validate_document(task_value, task_schema))
    if not isinstance(task_value, dict):
        return sorted(set(errors))
    errors.extend(_semantic_task_errors(task_value, directory, root))

    result_path = directory / "result.json"
    result_value: dict[str, Any] | None = None
    if result_path.exists():
        loaded_result, result_errors = _read_json(result_path)
        errors.extend(result_errors)
        if loaded_result is not READ_FAILED:
            result_schema = json.loads(RESULT_SCHEMA_PATH.read_text(encoding="utf-8"))
            errors.extend(f"result.json: {error}" for error in validate_document(loaded_result, result_schema))
            if isinstance(loaded_result, dict):
                result_value = loaded_result
                errors.extend(_semantic_result_errors(task_value, result_value, root))
    if check_git:
        if root is None:
            discovered = _git(directory, "rev-parse", "--show-toplevel")
            if discovered.returncode != 0:
                errors.append("--check-git requires a Git repository")
            else:
                root = Path(discovered.stdout.strip()).resolve()
        if result_value is None:
            errors.append("--check-git requires result.json")
        elif root is not None:
            errors.extend(_git_errors(task_value, result_value, root))
    return sorted(set(errors))


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace_dir", type=Path, help="Path to .trace/<effort-id>/<task-id>")
    parser.add_argument("--repo-root", type=Path, help="Repository root for path and Git checks")
    parser.add_argument("--check-git", action="store_true", help="Verify commits, trailers, and changed files")
    arguments = parser.parse_args(argv)
    errors = validate_trace_directory(arguments.trace_dir, arguments.repo_root, arguments.check_git)
    if errors:
        for error in errors:
            print(f"ERROR {error}")
        return 1
    task = json.loads((arguments.trace_dir / "task.json").read_text(encoding="utf-8"))
    print(f"OK {task['traceId']}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
