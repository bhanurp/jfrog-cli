# Chocolatey install performance (jfrog-cli#3423)

Report: "jfrog-cli-v2-jf takes ages to install".

## What this repo contains

`build/chocolatey/v2` (`jfrog-cli`) and `build/chocolatey/v2-jf` (`jfrog-cli-v2-jf`) are
identical except for `<id>` and `<title>` in the nuspec. Each has only:

- a nuspec packing `tools/**`,
- `tools/VERIFICATION.txt` (text only).

There is no `chocolateyInstall.ps1`, no download, no checksum step and no custom shim
logic. The Windows executable is not committed. The release pipeline copies it into
`tools/` before `choco pack` (see `README.md` and `Jenkinsfile-dev-build`), so the
executable is embedded in the `.nupkg`.

## Conclusion

Nothing in this repo makes `v2-jf` slower than `v2`, so there is no in-repo fix. The
packages are structurally the same. The only difference at install time is the embedded
binary (`jf.exe` vs `jfrog.exe`).

Likely sources of the delay, all outside this repo:

1. Package size: the whole CLI binary is inside the nupkg, so install time is dominated
   by download and unzip. Chocolatey also creates a shim for the `.exe`.
2. The Chocolatey community repository's moderation and virus scan on new versions.
   It runs per submitted version and can delay availability.
3. Local antivirus scanning of the large unsigned-on-extract binary.
4. The release pipeline that builds and pushes the package. It is not defined in this
   repo, so it cannot be changed here.

I could not read the issue thread (no API access to `jfrog/jfrog-cli` from the session),
so this is based on the repo contents only and is not confirmed against a reproduction.

## Suggested follow-ups (need action outside this repo)

- Compare nupkg sizes of `jfrog-cli` and `jfrog-cli-v2-jf` as published, and the
  pipeline's strip/compression flags.
- If a download-based package is wanted (small nupkg plus `chocolateyInstall.ps1` using
  `Install-ChocolateyZipPackage` with a checksum), that is a packaging redesign to be
  decided by the maintainers.
- Check the moderation status of the slow version on the Chocolatey package page.
