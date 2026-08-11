#!/usr/bin/env bash

set -euo pipefail

repository_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
migration_directory="${repository_root}/db/migrations"

shopt -s nullglob
migration_files=("${migration_directory}"/*.sql)
if [[ ${#migration_files[@]} -eq 0 ]]; then
	echo "no SQL migrations found in ${migration_directory}" >&2
	exit 1
fi

for migration_file in "${migration_files[@]}"; do
	if perl -0pe 's{/\*.*?\*/}{}gs; s{--[^\n]*}{}g' "${migration_file}" |
		grep -Eiq 'FOREIGN[[:space:]]+KEY|REFERENCES[[:space:]]+|ON[[:space:]]+DELETE'; then
		echo "foreign-key or cascade syntax found in ${migration_file}" >&2
		exit 1
	fi
done

echo "checked ${#migration_files[@]} migration files: no foreign-key or cascade syntax found"
