from __future__ import annotations

import contextlib
import copy
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


SKILL_DIR = Path(__file__).resolve().parents[1]
SCRIPT_PATH = SKILL_DIR / "scripts" / "validate_trace.py"
FIXTURE_DIR = Path(__file__).parent / "fixtures" / "valid"


def load_validator():
    spec = importlib.util.spec_from_file_location("validate_trace", SCRIPT_PATH)
    if spec is None or spec.loader is None:
        raise RuntimeError(f"Unable to load {SCRIPT_PATH}")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def read_json(path: Path) -> dict[str, object]:
    return json.loads(path.read_text(encoding="utf-8"))


def write_json(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


class ValidateTraceTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.validator = load_validator()

    def setUp(self) -> None:
        self.temp_dir = tempfile.TemporaryDirectory()
        self.root = Path(self.temp_dir.name)
        self.trace_dir = self.root / ".trace" / "sample-effort" / "01-sample-task"
        self.trace_dir.parent.mkdir(parents=True)
        shutil.copytree(FIXTURE_DIR, self.trace_dir)

    def tearDown(self) -> None:
        self.temp_dir.cleanup()

    def task(self) -> dict[str, object]:
        return read_json(self.trace_dir / "task.json")

    def result(self) -> dict[str, object]:
        return read_json(self.trace_dir / "result.json")

    def test_valid_trace_has_no_errors(self) -> None:
        errors = self.validator.validate_trace_directory(self.trace_dir)
        self.assertEqual([], errors)

    def test_task_root_must_be_object_and_cli_does_not_crash(self) -> None:
        write_json(self.trace_dir / "task.json", [])
        output = io.StringIO()

        with contextlib.redirect_stdout(output):
            exit_code = self.validator.main([str(self.trace_dir)])

        self.assertEqual(1, exit_code)
        self.assertIn("ERROR $ must be object", output.getvalue())

    def test_task_null_root_is_rejected(self) -> None:
        write_json(self.trace_dir / "task.json", None)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("$ must be object", errors)

    def test_result_root_must_be_object(self) -> None:
        write_json(self.trace_dir / "result.json", [])

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("result.json: $ must be object", errors)

    def test_result_null_root_is_rejected(self) -> None:
        write_json(self.trace_dir / "result.json", None)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("result.json: $ must be object", errors)

    def test_schema_rejects_missing_and_unknown_fields(self) -> None:
        task = self.task()
        del task["title"]
        task["unexpected"] = True
        write_json(self.trace_dir / "task.json", task)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertTrue(any("$.title is required" in error for error in errors), errors)
        self.assertTrue(any("$.unexpected is not allowed" in error for error in errors), errors)

    def test_semantics_reject_broken_references_and_step_cycle(self) -> None:
        task = self.task()
        task["requirements"][0]["acceptanceIds"] = ["AC-404"]
        task["plan"]["steps"][0]["dependsOn"] = ["STEP-001"]
        write_json(self.trace_dir / "task.json", task)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertTrue(any("REQ-001 references unknown acceptance AC-404" in error for error in errors), errors)
        self.assertTrue(any("step dependency cycle" in error for error in errors), errors)

    def test_closed_task_requires_result(self) -> None:
        (self.trace_dir / "result.json").unlink()

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("closed task requires result.json", errors)

    def test_completed_result_requires_passed_acceptance(self) -> None:
        result = self.result()
        result["acceptanceResults"][0]["status"] = "failed"
        result["validation"]["status"] = "failed"
        result["validation"]["checks"][0]["status"] = "failed"
        result["validation"]["checks"][0]["exitCode"] = 1
        write_json(self.trace_dir / "result.json", result)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("completed result requires every required acceptance criterion to pass", errors)

    def test_completed_result_requires_validation_check_for_every_required_acceptance(self) -> None:
        task = self.task()
        task["requirements"][0]["acceptanceIds"].append("AC-002")
        task["acceptanceCriteria"].append(
            {
                "id": "AC-002",
                "statement": "A second required behavior is inspected.",
                "required": True,
                "verification": {
                    "method": "inspection",
                    "command": None,
                    "expected": "The behavior is present.",
                },
            }
        )
        task["plan"]["steps"][0]["acceptanceIds"].append("AC-002")
        write_json(self.trace_dir / "task.json", task)
        result = self.result()
        result["acceptanceResults"].append(
            {
                "acceptanceId": "AC-002",
                "status": "passed",
                "summary": "The result claims the inspection passed.",
                "evidenceRefs": [],
            }
        )
        write_json(self.trace_dir / "result.json", result)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("required acceptance AC-002 is not covered by a validation check", errors)

    def test_passed_command_check_requires_zero_exit_code(self) -> None:
        result = self.result()
        result["validation"]["checks"][0]["exitCode"] = 7
        write_json(self.trace_dir / "result.json", result)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("CHECK-001 passed command requires exitCode 0", errors)

    def test_automated_acceptance_requires_its_declared_command(self) -> None:
        result = self.result()
        result["validation"]["checks"][0]["command"] = None
        result["validation"]["checks"][0]["exitCode"] = None
        write_json(self.trace_dir / "result.json", result)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("CHECK-001 must use the declared command for automated acceptance AC-001", errors)

    def test_evidence_references_are_type_safe(self) -> None:
        result = self.result()
        result["evidence"][0]["type"] = "document"
        result["evidence"][0]["ref"] = "../../outside.log"
        write_json(self.trace_dir / "result.json", result)

        errors = self.validator.validate_trace_directory(self.trace_dir)

        self.assertIn("EVID-001 document evidence must use a safe path under .trace/sample-effort/01-sample-task/evidence/", errors)

    def test_git_check_requires_matching_task_id_trailer(self) -> None:
        self._create_source_files()
        self._git("init")
        self._git("config", "user.name", "Trace Test")
        self._git("config", "user.email", "trace@example.com")
        (self.root / "src").mkdir()
        (self.root / "src" / "sample.py").write_text("value = 1\n", encoding="utf-8")
        self._git("add", ".")
        self._git("commit", "-m", "feat: add sample behavior")
        sha_without_trailer = self._git("rev-parse", "HEAD").stdout.strip()
        self._set_git_shas(sha_without_trailer, sha_without_trailer)

        errors = self.validator.validate_trace_directory(self.trace_dir, self.root, check_git=True)
        self.assertTrue(any("missing trailer Task-ID: sample-effort/01-sample-task" in error for error in errors), errors)

        (self.root / "src" / "sample.py").write_text("value = 2\n", encoding="utf-8")
        self._git("add", "src/sample.py")
        self._git("commit", "-m", "fix: finish sample behavior", "-m", "Task-ID: sample-effort/01-sample-task")
        sha_with_trailer = self._git("rev-parse", "HEAD").stdout.strip()
        self._set_git_shas(sha_without_trailer, sha_with_trailer)

        errors = self.validator.validate_trace_directory(self.trace_dir, self.root, check_git=True)
        self.assertEqual([], errors)

    def test_cli_returns_nonzero_and_prints_each_error(self) -> None:
        task = self.task()
        del task["summary"]
        write_json(self.trace_dir / "task.json", task)
        output = io.StringIO()

        with contextlib.redirect_stdout(output):
            exit_code = self.validator.main([str(self.trace_dir)])

        self.assertEqual(1, exit_code)
        self.assertIn("ERROR $.summary is required", output.getvalue())

    def _create_source_files(self) -> None:
        paths = [
            ".scratch/sample-effort/spec.md",
            ".scratch/sample-effort/map.md",
            ".scratch/sample-effort/issues/01-sample-task.md",
        ]
        for relative in paths:
            path = self.root / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text("sample\n", encoding="utf-8")

    def _set_git_shas(self, base_sha: str, implementation_sha: str) -> None:
        task = self.task()
        task["execution"]["baseCommit"] = base_sha
        write_json(self.trace_dir / "task.json", task)
        result = self.result()
        result["changes"]["commits"] = [
            {
                "sha": implementation_sha,
                "subject": "sample implementation",
                "role": "implementation",
            }
        ]
        result["provenance"]["baseCommit"] = base_sha
        result["provenance"]["implementationHead"] = implementation_sha
        write_json(self.trace_dir / "result.json", result)

    def _git(self, *args: str) -> subprocess.CompletedProcess[str]:
        environment = os.environ.copy()
        environment["GIT_CONFIG_NOSYSTEM"] = "1"
        return subprocess.run(
            ["git", *args],
            cwd=self.root,
            env=environment,
            check=True,
            capture_output=True,
            text=True,
        )


if __name__ == "__main__":
    unittest.main()
