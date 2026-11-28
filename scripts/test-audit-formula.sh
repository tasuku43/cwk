#!/usr/bin/env bash
# Prove Formula audit cleanup never removes a pre-existing user tap.
set -euo pipefail
cd "$(dirname "$0")/.."

test_root=$(mktemp -d "${TMPDIR:-/tmp}/cwk-audit-test.XXXXXXXX")
cleanup() { rm -rf -- "$test_root"; }
trap cleanup EXIT

fake_brew=$PWD/scripts/testdata/fake-brew.sh
formula=$test_root/cwk.rb
printf '%s\n' \
  'class Cwk < Formula' \
  '  def install' \
  '    doc.install "LICENSE", "THIRD_PARTY_NOTICES"' \
  '  end' \
  'end' >"$formula"
chmod 0600 "$formula"
legacy_tap=cwk-ci/audit

missing_notices_formula=$test_root/cwk-missing-notices.rb
printf '%s\n' 'class Cwk < Formula' 'end' >"$missing_notices_formula"
if BREW_COMMAND=$fake_brew AUDIT_FORMULA_BINARY=cwk \
  scripts/audit-formula.sh "$missing_notices_formula" >/dev/null 2>&1; then
  echo "audit-formula accepted a Formula that discards release notices" >&2
  exit 1
fi

run_case() {
  expected=$1
  audit_failure=$2
  readall_failure=$3
  case_root=$test_root/$expected
  mkdir -p "$case_root"
  mkdir -p "$case_root/tmp"
  log=$case_root/brew.log
  : >"$log"

  set +e
  FAKE_BREW_LOG=$log \
    FAKE_BREW_ROOT=$case_root \
    FAKE_BREW_EXISTING_TAP=$legacy_tap \
    FAKE_BREW_EXPECT_CONFIG_ROOT=$case_root/tmp \
    FAKE_BREW_AUDIT_FAIL=$audit_failure \
    FAKE_BREW_READALL_FAIL=$readall_failure \
    FAKE_BREW_EXPECT_FORMULA_MODE=644 \
    TMPDIR=$case_root/tmp \
    BREW_COMMAND=$fake_brew \
    AUDIT_FORMULA_BINARY=cwk \
    scripts/audit-formula.sh "$formula" >/dev/null 2>&1
  status=$?
  set -e

  if [[ $expected == success && $status -ne 0 ]]; then
    echo "audit-formula success fixture failed with status $status" >&2
    exit 1
  fi
  if [[ $expected != success && $status -eq 0 ]]; then
    echo "audit-formula failure fixture unexpectedly succeeded" >&2
    exit 1
  fi
  if grep -Fxq "untap $legacy_tap" "$log"; then
    echo "audit-formula removed a pre-existing user tap" >&2
    exit 1
  fi
  created_tap=$(awk '$1 == "tap-new" && $2 == "--no-git" { print $3 }' "$log")
  if [[ -z $created_tap || $created_tap == "$legacy_tap" ]]; then
    echo "audit-formula did not create a unique owned tap" >&2
    exit 1
  fi
  if [[ $(grep -Fc "untap $created_tap" "$log") -ne 1 ]]; then
    echo "audit-formula did not clean up exactly its owned tap" >&2
    exit 1
  fi
  formula_ref=$created_tap/cwk
  if [[ $(grep -Fc "trust --formula $formula_ref" "$log") -ne 1 ]]; then
    echo "audit-formula did not trust only its exact temporary Formula" >&2
    exit 1
  fi
  trust_line=$(grep -n -F "trust --formula $formula_ref" "$log" | cut -d: -f1)
  readall_line=$(grep -n -F "readall --no-simulate $created_tap" "$log" | cut -d: -f1)
  linux_arm_line=$(grep -n -F "readall --os=linux --arch=arm $created_tap" "$log" | cut -d: -f1)
  untap_line=$(grep -n -F "untap $created_tap" "$log" | cut -d: -f1)
  if ((trust_line >= readall_line || readall_line >= linux_arm_line || linux_arm_line >= untap_line)); then
    echo "audit-formula trust, readall, and cleanup order is invalid" >&2
    exit 1
  fi
  if [[ $readall_failure == true ]]; then
    if grep -Fq "audit --strict $formula_ref" "$log"; then
      echo "audit-formula continued after readall failed" >&2
      exit 1
    fi
  else
    linux_intel_line=$(grep -n -F "readall --os=linux --arch=intel $created_tap" "$log" | cut -d: -f1)
    audit_line=$(grep -n -F "audit --strict $formula_ref" "$log" | cut -d: -f1)
    if ((linux_arm_line >= linux_intel_line || linux_intel_line >= audit_line || audit_line >= untap_line)); then
      echo "audit-formula readall, audit, and cleanup order is invalid" >&2
      exit 1
    fi
  fi
}

run_case success false false
run_case audit-failure true false
run_case readall-failure false true

echo "test-audit-formula: OK"
