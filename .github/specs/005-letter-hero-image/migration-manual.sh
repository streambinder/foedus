#!/usr/bin/env bash
# Manual migration for foedus spec 005 — letter hero image.
#
# MANUAL SCRIPT. Never run from CI, never run from the application, never
# run by an agent on the live databases. Davide runs it once, with sudo,
# on lobster, BEFORE the implementation merges and deploys.
#
# What it does, per live instance (davideagnese, lorenzomargherita):
#   1. backs the SQLite file up with .backup (WAL-safe);
#   2. adds the three new settings columns (letter_hero_mode,
#      letter_hero_desktop_media_id, letter_hero_mobile_media_id);
#   3. verifies the columns, the default values on the existing row,
#      the integrity check, and that no row was lost.
#
# No service stop is needed: the running binary selects its columns
# explicitly, so it keeps working with the new columns present, and the
# new binary must not deploy before this script has run on both
# instances — GetSettings selects the new columns explicitly, so a live
# database without them fails the homepage, the letter, and the
# dashboard loads.
#
# The script is safe to re-run: each ALTER runs only when its column
# does not exist yet, and the backup name carries the run date.
#
# Usage (on lobster, as root or with sudo):
#   sudo bash migration-manual.sh
#
# sqlite3 3.51.2 on lobster supports every statement below. The
# REFERENCES clauses match the existing media-id columns
# (ceremony_media_id, stamp_media_id, ...): they document the link,
# the application enforces it.

set -euo pipefail

BASE="/var/lib/foedus"
INSTANCES=(davideagnese lorenzomargherita)
STAMP="$(date +%Y%m%d)"

command -v sqlite3 >/dev/null 2>&1 || {
	echo "sqlite3 not found" >&2
	exit 1
}

# add_column DB COLUMN DEFINITION — adds the column only when it is
# not there yet, so a second run is a no-op for the columns it added.
add_column() {
	local db="$1" column="$2" definition="$3"
	if sqlite3 "$db" "PRAGMA table_info(settings);" | grep -q "|${column}|"; then
		echo "  column ${column} already present, skipping"
		return 0
	fi
	sqlite3 "$db" "ALTER TABLE settings ADD COLUMN ${column} ${definition};"
	echo "  added column ${column}"
}

# check DB WHAT EXPECTED ACTUAL — fails the script on a mismatch.
check() {
	local db="$1" what="$2" expected="$3" actual="$4"
	if [ "$actual" != "$expected" ]; then
		echo "  FAIL ${what}: got '${actual}', want '${expected}'" >&2
		exit 1
	fi
	echo "  ok ${what}: ${actual}"
}

# check_column DB NAME TYPE NOTNULL DEFAULT PK — fails the script
# unless PRAGMA table_info lists the column with exactly that
# declaration. The cid prefix varies with the column position, so the
# match is on the "|name|type|notnull|dflt|pk" suffix.
check_column() {
	local db="$1" name="$2" type="$3" notnull="$4" dflt="$5" pk="$6"
	if ! sqlite3 "$db" "PRAGMA table_info(settings);" | grep -q "|${name}|${type}|${notnull}|${dflt}|${pk}$"; then
		echo "  FAIL column ${name}: declaration differs from ${type} NOTNULL=${notnull} DEFAULT=${dflt}" >&2
		sqlite3 "$db" "PRAGMA table_info(settings);" | grep "|${name}|" >&2 || true
		exit 1
	fi
	echo "  ok column ${name}: ${type} NOTNULL=${notnull} DEFAULT=${dflt:-<none>}"
}

for instance in "${INSTANCES[@]}"; do
	db="${BASE}/${instance}/data.db"
	echo "== ${instance}: ${db}"
	test -f "$db" || {
		echo "  database file missing" >&2
		exit 1
	}
	test -w "$db" || {
		echo "  database file not writable — run with sudo" >&2
		exit 1
	}

	backup="${db}.bak.${STAMP}-005"
	sqlite3 "$db" ".backup ${backup}"
	test -s "$backup" || {
		echo "  backup missing or empty: ${backup}" >&2
		exit 1
	}
	echo "  backup written: ${backup}"

	settings_before="$(sqlite3 "$db" "SELECT count(*) FROM settings;")"
	media_before="$(sqlite3 "$db" "SELECT count(*) FROM media;")"
	echo "  rows before: settings=${settings_before} media=${media_before}"

	add_column "$db" "letter_hero_mode" "TEXT NOT NULL DEFAULT 'none'"
	add_column "$db" "letter_hero_desktop_media_id" "INTEGER REFERENCES media(id)"
	add_column "$db" "letter_hero_mobile_media_id" "INTEGER REFERENCES media(id)"

	# the new columns, with the declared types and defaults.
	check_column "$db" "letter_hero_mode" "TEXT" "1" "'none'" "0"
	check_column "$db" "letter_hero_desktop_media_id" "INTEGER" "0" "" "0"
	check_column "$db" "letter_hero_mobile_media_id" "INTEGER" "0" "" "0"

	# the existing row keeps its values and takes the defaults: mode
	# 'none', both media ids NULL, so the letter renders exactly as
	# today until an admin changes the dropdown.
	check "$db" "existing row defaults" "ok" \
		"$(sqlite3 "$db" "SELECT CASE WHEN letter_hero_mode = 'none' AND letter_hero_desktop_media_id IS NULL AND letter_hero_mobile_media_id IS NULL THEN 'ok' ELSE 'BAD' END FROM settings WHERE id = 1;")"

	check "$db" "integrity_check" "ok" \
		"$(sqlite3 "$db" "PRAGMA integrity_check;")"
	check "$db" "settings rows after" "$settings_before" \
		"$(sqlite3 "$db" "SELECT count(*) FROM settings;")"
	check "$db" "media rows after" "$media_before" \
		"$(sqlite3 "$db" "SELECT count(*) FROM media;")"
done

echo "migration complete on both instances: backup, columns, defaults, integrity, row counts all verified."
