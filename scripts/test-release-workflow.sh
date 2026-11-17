#!/usr/bin/env bash
# Prove that release workflow policy rejects credential and shared-tap drift.
# GitHub expressions are intentionally passed as literal mutation fixtures.
# shellcheck disable=SC2016
set -euo pipefail

repo_root=$(cd "$(dirname "$0")/.." && pwd)
cd "$repo_root"
checker=./scripts/lint-release-workflow.sh
workflow=.github/workflows/release.yml
tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/cwk-release-workflow.XXXXXXXX")
trap 'rm -rf -- "$tmpdir"' EXIT

fail() {
  printf '%s\n' "$1" >&2
  exit 1
}

expect_rejected() {
  local name=$1
  local mutant=$2
  if "$checker" "$mutant" >/dev/null 2>&1; then
    fail "release workflow mutation was accepted: $name"
  fi
}

replace_nth_line() {
  local name=$1
  local from=$2
  local to=$3
  local occurrence=${4:-1}
  local mutant="$tmpdir/${name}.yml"
  if ! awk -v from="$from" -v to="$to" -v wanted="$occurrence" '
    $0 == from {
      seen++
      if (seen == wanted) {
        $0=to
        changed=1
      }
    }
    { print }
    END { if (!changed) exit 42 }
  ' "$workflow" >"$mutant"; then
    fail "could not construct release workflow mutation: $name"
  fi
  expect_rejected "$name" "$mutant"
}

insert_after_line() {
  local name=$1
  local after=$2
  local inserted=$3
  local occurrence=${4:-1}
  local mutant="$tmpdir/${name}.yml"
  if ! awk -v after="$after" -v inserted="$inserted" -v wanted="$occurrence" '
    { print }
    $0 == after {
      seen++
      if (!changed && seen == wanted) {
        print inserted
        changed=1
      }
    }
    END { if (!changed) exit 42 }
  ' "$workflow" >"$mutant"; then
    fail "could not construct release workflow mutation: $name"
  fi
  expect_rejected "$name" "$mutant"
}

insert_token_consumer() {
  local mutant="$tmpdir/extra-token-consumer.yml"
  if ! awk '
    { print }
    $0 == "          persist-credentials: false" {
      seen++
      if (!changed && seen == 5) {
        print "      - name: App tokenを直接利用"
        print "        env:"
        print "          GH_TOKEN: ${{ steps.homebrew-token.outputs.token }}"
        print "        run: git -C homebrew-tap push origin HEAD:main"
        changed=1
      }
    }
    END { if (!changed) exit 42 }
  ' "$workflow" >"$mutant"; then
    fail "could not construct release workflow mutation: extra-token-consumer"
  fi
  expect_rejected "extra-token-consumer" "$mutant"
}

"$checker" "$workflow" >/dev/null

replace_nth_line missing-windows-arm64 \
  '            goarch: arm64' \
  '            goarch: missing' \
  3
replace_nth_line duplicate-windows-arm64 \
  '          - goos: windows' \
  '          - goos: linux' \
  2
insert_matrix_target() {
  local name=$1 target_os=$2 target_arch=$3
  local mutant="$tmpdir/${name}.yml"
  awk -v target_os="$target_os" -v target_arch="$target_arch" '
    { print }
    $0 == "            goarch: arm64" {
      seen++
      if (seen == 3) {
        print "          - goos: " target_os
        print "            goarch: " target_arch
        changed=1
      }
    }
    END { if (!changed) exit 42 }
  ' "$workflow" >"$mutant" || fail "could not construct release workflow mutation: $name"
  expect_rejected "$name" "$mutant"
}
insert_matrix_target duplicate-build-target windows arm64
insert_matrix_target extra-build-target freebsd amd64
insert_after_line build-job-extra-permission \
  '    runs-on: ubuntu-latest' \
  '    permissions: { contents: write }' \
  2
replace_nth_line ignored-checksum-name-set \
  '          test "${checksum_archives[*]}" = "${expected_archives[*]}"' \
  '          true'
replace_nth_line legacy-tag-downgrade \
  '            v0.1.0|v0.1.1|v0.2.0|v0.2.1|v0.2.2|v0.2.3|v0.2.4|v0.3.2|v0.4.0) ;;' \
  '            *) ;;'
insert_after_line workflow-level-env \
  'name: Release' \
  'env: { NODE_OPTIONS: "--require=/tmp/read-action-input.js" }'
insert_after_line workflow-level-defaults \
  'name: Release' \
  'defaults: { run: { shell: "bash --noprofile --norc -eo pipefail {0}" } }'
replace_nth_line workflow-root-permission \
  '  contents: read' \
  '  contents: write'
replace_nth_line generated-release-notes \
  '          args=(--verify-tag --title "${tag}" --notes-from-tag)' \
  '          args=(--verify-tag --title "${tag}" --generate-notes)'
replace_nth_line optional-recovery-tag \
  '        required: true' \
  '        required: false'
replace_nth_line unpinned-publish-tag-checkout \
  '          ref: ${{ needs.preflight.outputs.tag }}' \
  '          ref: ${{ github.ref }}'
replace_nth_line nonstable-recovery-tag \
  '            go run ./tools/releaseversion --stable "${tag}" >>"${GITHUB_OUTPUT}"' \
  '            go run ./tools/releaseversion "${tag}" >>"${GITHUB_OUTPUT}"'
replace_nth_line moving-recovery-revision \
  '          revision=$(git rev-parse --verify "${tag}^{commit}")' \
  '          revision=$(git rev-parse --verify HEAD)'
replace_nth_line prerelease-formula-recovery \
  "    if: github.event_name == 'workflow_dispatch' && needs.preflight.outputs.stable == 'true'" \
  "    if: github.event_name == 'workflow_dispatch'"
replace_nth_line ignored-release-metadata \
  '          test "${metadata}" = "${expected_metadata}"' \
  '          true'
replace_nth_line ignored-release-checksums \
  '          (cd dist && sha256sum --check --strict checksums.txt)' \
  '          true'
insert_after_line workflow-root-extra-permission \
  '  contents: read' \
  '  issues: write'
replace_nth_line repository-scope \
  '          repositories: homebrew-tap' \
  '          repositories: homebrew-tap,other'
replace_nth_line requested-permission \
  '          permission-pull-requests: write' \
  '          permission-pull-requests: read'
insert_after_line extra-permission \
  '          permission-pull-requests: write' \
  '          permission-issues: write'
replace_nth_line source-token-permissions \
  '      contents: read' \
  '      contents: write'
replace_nth_line publish-source-token-permissions \
  '    permissions: {}' \
  '    permissions: write-all'
insert_after_line ignored-Formula-job \
  '    runs-on: macos-15' \
  '    continue-on-error: true'
replace_nth_line missing-audit-dependency \
  '    needs: [preflight, formula]' \
  '    needs: [preflight]'
replace_nth_line checksum-action \
  '        uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8' \
  '        run: true' \
  2
replace_nth_line tap-destination \
  '          repository: tasuku43/homebrew-tap' \
  '          repository: tasuku43/cwk'
replace_nth_line pull-request-token \
  '          token: ${{ steps.homebrew-token.outputs.token }}' \
  '          token: ${{ github.token }}' \
  2
replace_nth_line pull-request-path \
  '          path: homebrew-tap' \
  '          path: .' \
  2
replace_nth_line staged-path \
  '          add-paths: Formula/cwk.rb' \
  '          add-paths: Formula/*.rb'
replace_nth_line pull-request-base \
  '          base: main' \
  '          base: develop'
replace_nth_line pull-request-title \
  '          title: "Update Homebrew formula for ${{ needs.preflight.outputs.tag }}"' \
  '          title: "Formula update for ${{ needs.preflight.outputs.tag }}"'
replace_nth_line persisted-tap-credential \
  '          persist-credentials: false' \
  '          persist-credentials: true' \
  5
replace_nth_line Formula-source-binding \
  '          source_formula="${RUNNER_TEMP}/audited-formula/cwk.rb"' \
  '          source_formula="Formula/cwk.rb"'
replace_nth_line symlinked-Formula-directory \
  '          test ! -L "${formula_dir}"' \
  '          true'
replace_nth_line symlinked-Formula-target \
  '          test ! -L "${target_formula}"' \
  '          true'
insert_after_line publish-job-env-after-steps \
  '            Formulaは正確なtag sourceからrenderし、checksum固定とauditを完了しています。' \
  '    env: { NODE_OPTIONS: "--require=/tmp/read-action-input.js" }'
replace_nth_line disabled-audit \
  '          ./scripts/audit-formula.sh "${formula}"' \
  '          ./scripts/audit-formula.sh "${formula}" || true'
insert_after_line ignored-audit-step \
  '        id: formula' \
  '        continue-on-error: true'
insert_after_line repository-code-in-publish-job \
  '          test ! -L "${entries[0]}"' \
  '      - run: ./scripts/render-formula.sh'
insert_token_consumer
insert_after_line anonymous-token-consumer \
  '          persist-credentials: false' \
  "      - run: GH_TOKEN=\"\${{ steps['homebrew-token'].outputs.token }}\" git -C homebrew-tap push origin HEAD:main" \
  5
insert_after_line extra-token-action \
  '          persist-credentials: false' \
  '      - uses: actions/create-github-app-token@64ab729a6294000f5aa4a4bc0b73d1f32bc45510 # v3' \
  5
insert_after_line secret-outside-token-step \
  '          persist-credentials: false' \
  '          leaked: ${{ secrets.HOMEBREW_APP_KEY }}' \
  5
insert_after_line whole-secrets-context \
  '          persist-credentials: false' \
  '          leaked: ${{ toJSON(secrets) }}' \
  5
insert_after_line duplicate-secret-reference \
  '            Formulaは正確なtag sourceからrenderし、checksum固定とauditを完了しています。' \
  '            ${{ secrets.HOMEBREW_APP_KEY }}'
insert_after_line ignored-pull-request \
  '            Formulaは正確なtag sourceからrenderし、checksum固定とauditを完了しています。' \
  '        continue-on-error: true'

# Execute the exact GitHub recovery block against synthetic local assets on
# Linux, where the workflow's bash and GNU coreutils are available.
if [[ $(uname -s) == Linux ]]; then
  recovery_block="$tmpdir/recovery-block.sh"
  awk '
    $0 == "      - name: 公開済み資産とchecksumを検証" { step=1; next }
    step && /^      - name:/ { exit }
    step && $0 == "        run: |" { code=1; next }
    code && /^          / { print substr($0, 11) }
  ' "$workflow" >"$recovery_block"
  [[ -s $recovery_block ]] || fail "could not extract recovery verification"
  recovery_case() {
    local name=$1 tag=$2 layout=$3 mutation=$4 want=$5
    local dir="$tmpdir/$name" arch suffix first_line
    mkdir -p "$dir/dist"
    for arch in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64 windows_amd64; do
      suffix=tar.gz
      [[ $arch == windows_* ]] && suffix=zip
      printf '%s\n' "$arch" >"$dir/dist/cwk_${tag}_${arch}.${suffix}"
    done
    if [[ $layout == six ]]; then
      printf '%s\n' windows_arm64 >"$dir/dist/cwk_${tag}_windows_arm64.zip"
    fi
    (cd "$dir/dist" && sha256sum -- *.tar.gz *.zip | sort -k2 >checksums.txt)
    case "$mutation" in
      duplicate) sed -i '$d' "$dir/dist/checksums.txt"; first_line=$(head -n 1 "$dir/dist/checksums.txt"); printf '%s\n' "$first_line" >>"$dir/dist/checksums.txt" ;;
      missing) sed -i '$d' "$dir/dist/checksums.txt" ;;
      extra) printf '%064d  unexpected.zip\n' 0 >>"$dir/dist/checksums.txt" ;;
      wrong-digest) sed -i '1s/^[0-9a-f]\{64\}/0000000000000000000000000000000000000000000000000000000000000000/' "$dir/dist/checksums.txt" ;;
      corrupt) sed -i '1s/^[0-9a-f]/x/' "$dir/dist/checksums.txt" ;;
      none) ;;
      *) fail "unknown synthetic mutation: $mutation" ;;
    esac
    sed 's/${{ needs.preflight.outputs.tag }}/'"$tag"'/g' "$recovery_block" >"$dir/check.sh"
    if (cd "$dir" && bash -euo pipefail check.sh >/dev/null 2>&1); then
      [[ $want == pass ]] || fail "recovery accepted invalid case: $name"
    else
      [[ $want == fail ]] || fail "recovery rejected valid case: $name"
    fi
  }
  recovery_case legacy-good v0.4.0 five none pass
  recovery_case current-good v0.5.0 six none pass
  recovery_case legacy-extra-arch v0.4.0 six none fail
  recovery_case current-missing-arch v0.5.0 five none fail
  recovery_case duplicate-checksum v0.5.0 six duplicate fail
  recovery_case missing-checksum v0.5.0 six missing fail
  recovery_case extra-checksum v0.5.0 six extra fail
  recovery_case wrong-valid-digest v0.5.0 six wrong-digest fail
  recovery_case corrupt-checksum v0.5.0 six corrupt fail
fi

printf '%s\n' "test-release-workflow: OK"
