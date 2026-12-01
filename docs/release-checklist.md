# Release checklist: mothdex-cli

Owner: Guindaste. For 0.2.x and later; the first release is recorded in
[release-v0.1.0-checklist.md](release-v0.1.0-checklist.md). How the pipeline works: [release.md](release.md); artifact
names and contents: [contracts/cli/release-artifacts.md](contracts/cli/release-artifacts.md). Steps marked **OWNER OK**
create the tag, publish or change repository settings, and need the owner's explicit approval.

## 1. Before the tag

1. Every pull request of the release is merged with its reviews, CI is green on `main`, and `gitleaks git --redact` is
   clean on a fresh clone.
2. If the embedded Sigstore trusted root is due, refresh it as [release.md](release.md) describes.
3. Prepare pull request: `scripts/changelog-fold.sh --release X.Y.Z`; check that README and `docs/` describe this
   release. When a file was added to `THIRD_PARTY/`, its name is in `NOTICE_NAMES` (`install.sh`) and `$NoticeNames`
   (`install.ps1`). Merge.
4. The commit to tag is that merge commit on `main`, with CI green on it: `git rev-parse origin/main`.

## 2. Tag and publish

5. **Tag (OWNER OK)**, annotated, never moved or reused:

   ```sh
   git fetch origin
   git tag -a vX.Y.Z -m "mothdex-cli vX.Y.Z" <sha>
   git push origin vX.Y.Z
   ```

6. `release.yml` builds, signs and checks the output (`scripts/verify-dist.sh`), attests, then waits in `publish`.
7. **Approve the `release` environment (OWNER OK)** only after `build` and `attest` are green and the `build` log shows
   `verify-dist: ok (version X.Y.Z ...`. A tag with `-` is published as a pre-release.

## 3. Verify the published release

Run in a new empty directory, with `gh`, `cosign`, `jq`, `unzip` and `sha256sum`.

```sh
TAG=vX.Y.Z
VERSION=${TAG#v}
gh release download "$TAG" --repo Or4cu1o/mothdex-cli
gh release view "$TAG" --repo Or4cu1o/mothdex-cli --json assets --jq '.assets | length'   # expect 33
wc -l < checksums.txt                                                                     # expect 31
```

The 33 assets are 9 CLI archives, 5 GUI archives, 14 SBOMs, `install.sh`, `install.ps1`, `install.cmd`,
`checksums.txt` and `checksums.txt.sigstore.json`. `checksums.txt` lists the first 31.

1. **Checksums:** `sha256sum --check --strict checksums.txt`, 31 lines OK.
2. **Signature and signer:**

   ```sh
   cosign verify-blob --bundle checksums.txt.sigstore.json \
     --certificate-oidc-issuer https://token.actions.githubusercontent.com \
     --certificate-identity "https://github.com/Or4cu1o/mothdex-cli/.github/workflows/release.yml@refs/tags/$TAG" \
     checksums.txt
   ```

3. **Attestation** of every file listed in `checksums.txt` and of `checksums.txt` itself (32 files). The bundle
   `checksums.txt.sigstore.json` has no attestation, by design: it is the signature of `checksums.txt`.

   ```sh
   SHA=$(gh api "repos/Or4cu1o/mothdex-cli/commits/$TAG" --jq .sha)
   for f in checksums.txt $(awk '{print $2}' checksums.txt); do
     gh attestation verify "$f" --repo Or4cu1o/mothdex-cli \
       --signer-workflow Or4cu1o/mothdex-cli/.github/workflows/release.yml \
       --source-ref "refs/tags/$TAG" --source-digest "$SHA" --deny-self-hosted-runners || echo "FAILED: $f"
   done
   ```

4. **SBOMs:** all 14 are valid JSON and list `golang.org/x/crypto`, the GUI ones included:

   ```sh
   for f in *.sbom.json; do jq -e . "$f" >/dev/null && grep -q golang.org/x/crypto "$f" || echo "FAILED: $f"; done
   ```

5. **Archive members** (`tar -tzf`, `unzip -l`), and nothing else:
   - CLI: `mothdex` (`mothdex.exe`), `LICENSE`, `README.md`, `CHANGELOG.md`, `THIRD_PARTY/go-modules-mothdex.txt`.
   - GUI: `mothdex-gui` (`mothdex-gui.exe` and `SDL2.dll` on Windows), `LICENSE`, `README.md`, `CHANGELOG.md` and the
     files of `THIRD_PARTY/` in the repository at the tag.
   `mothdex-gui.exe` carries the icon: from a checkout of the tag, `go run ./scripts/gen-winres -verify <path to the exe>`
   prints nothing. On Windows, Explorer shows the moth on the extracted file.
6. **Binary:** the `linux_amd64` CLI prints `mothdex X.Y.Z (commit <7 chars of SHA>, <commit date>)` for `--version`.
7. **Installers:** each published copy names this release (`STAMPED_VERSION="X.Y.Z"` in `install.sh`,
   `$StampedVersion = 'X.Y.Z'` in `install.ps1`, `releases/download/vX.Y.Z/install.ps1` in `install.cmd`). Then, from
   the downloaded file:

   ```sh
   sh install.sh --dry-run                                       # verifies, installs nothing
   sh install.sh --bin-dir "$(mktemp -d)/bin" --no-modify-path   # real install into a scratch folder
   ```

   On Windows: `.\install.ps1 -DryRun`, then a real install with a scratch `-BinDir` and `-NoModifyPath`. After the
   release is `latest`, run the one-line commands of the [README](../README.md#install) on a clean machine or user.
8. **Upgrade:** from the previous release installed by the installer, `mdex upgrade -f` reaches `X.Y.Z`; then
   `--uninstall` leaves no file of the installer in the folder.

Record what was run and what was not (real handhelds, macOS).

## 4. Rollback

- **The tag run failed before `publish`:** nothing was published. Fix, merge and use a new tag.
- **The release is published but wrong:** mark it as a pre-release or draft (`gh release edit vX.Y.Z --prerelease`,
  **OWNER OK**) so it stops being `latest`, say why in its notes, and ship the next patch version. Releases and tags
  are not moved or deleted.
- The pipeline holds no long-lived secret (keyless signing), so there is nothing to rotate.
