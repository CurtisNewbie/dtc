**Status:** done

## Problem Statement

dtc currently builds the desktop app into a local `bin/` directory through the build script, but installing the app means manually copying the built bundle into an Applications folder. The user wants one script that both builds the app and installs the app.

## Solution

Add `scripts/install.sh`, an installer that builds the desktop app using the existing build script, then installs the built `Dtc.app` bundle into `/Applications` by default or into an explicitly supplied existing destination directory. It replaces an existing `Dtc.app` unconditionally, prints the installed app path, and does not launch the app. A missing destination directory or invalid argument count fails with a non-zero exit. The standalone `dtc` backend binary is not installed to the PATH. The README documents the install command, and the repository check script runs a new install test.

## Repos

- dtc — base `main`

## User Stories

1. As a dtc user, I want to run `./scripts/install.sh` to build the desktop app and install `Dtc.app` into `/Applications` in one step, so that I do not copy the bundle by hand.
2. As a dtc user, I want to run `./scripts/install.sh <dir>` to install `Dtc.app` into a specific existing directory, so that I can install into a per-user Applications folder or another chosen location.
3. As a dtc user, I want to run the installer from any working directory, so that the script finds the repository and its build script regardless of where I invoke it.
4. As a dtc user reinstalling the app, I want the existing `Dtc.app` at the destination replaced by the freshly built bundle, so that stale files from an older bundle do not remain.
5. As a dtc user with the app running during install, I want the install to proceed without a process check, knowing the running process keeps its old executable until I quit and the next launch uses the new bundle.
6. As a dtc user, I want the installer to print the installed app path and not launch the app, so that I control when it starts.
7. As a dtc user, I want a missing or non-directory destination to fail with a clear error and non-zero exit, so that the script does not create directories or copy somewhere unintended.
8. As a dtc user, I want extra positional arguments to fail with a usage error and non-zero exit, so that mistakes in the command line are caught.
9. As a dtc user, I want a failed build to abort the install before touching the destination, so that an existing installation stays intact.
10. As a dtc user, I want the installed bundle to contain the built executables and retain a valid ad-hoc code signature, so that macOS can launch it normally.
11. As a dtc user, I want only `Dtc.app` installed, with no changes to my PATH or standalone backend installation, so that the install stays focused on the desktop app.
12. As a maintainer, I want the README to document the install command, so that users know how to install the app.
13. As a maintainer, I want the repository check script to run the install test, so that install behavior stays verified alongside the existing checks.

## Implementation Decisions

- The deliverable is a new executable shell script named `scripts/install.sh`, following the repository's bash script conventions.
- The installer always builds the app by invoking the existing desktop build script before installing; there is no flag to skip the build.
- The installer accepts zero or one positional argument: no argument targets `/Applications`; one argument is the destination directory; more than one argument is a usage error.
- The destination directory must already exist and be a directory; the installer does not create it.
- The source bundle is the desktop app bundle produced by the build script; the installed location is `<destination>/Dtc.app`.
- The installer replaces any existing `Dtc.app` at the destination unconditionally. It performs no check for a running app and does not quit one; a running process keeps its old executable until quit, and the next launch uses the replacement.
- After a successful install, the installer prints the installed app path to standard output and does not launch the app.
- The installer does not install the standalone backend binary or modify PATH.
- A build failure aborts before the destination is modified. Errors go to standard error with a non-zero exit status.
- The copy preserves the bundle contents, executable bits, and ad-hoc code signature produced by the build script.
- The README documents building and installing the app through `scripts/install.sh`, including the default destination and optional destination argument.
- The repository check script runs a new shell install test.

## Testing Decisions

- Good tests exercise external behavior through the installer's CLI boundary and inspect the resulting destination bundle; they do not assert internal shell commands.
- The agreed seam is the `scripts/install.sh` CLI boundary, invoked from a new shell test script in the style of the existing build test.
- The test uses a temporary destination directory so it never touches the real `/Applications` directory. No mocking is needed for the copy behavior.
- Scenarios covered: installing into a temp destination from another working directory, verifying the installed bundle contains both executables and passes code-signature verification, verifying old bundle contents are replaced, verifying the printed installed path, verifying a missing destination directory fails non-zero, and verifying extra arguments fail non-zero.
- The install test is wired into the repository check script alongside the existing build test.

## Required Skills

None — `AGENTS.md` already names the required skills for this repository.

## Acceptance Criteria

- [x] `./scripts/install.sh` builds the desktop app and installs `Dtc.app` into `/Applications` by default, prints the installed path, and does not launch the app.
- [x] `./scripts/install.sh <dir>` installs `Dtc.app` into an existing `<dir>` from any working directory.
- [x] More than one positional argument fails non-zero with a usage error.
- [x] A missing or non-directory destination fails non-zero without creating directories or modifying the filesystem.
- [x] An existing `Dtc.app` at the destination is replaced by the new bundle with no stale files left from the old bundle.
- [x] A running app does not block install, and no process check or quit action is performed.
- [x] A failed build exits non-zero before modifying the destination.
- [x] The installed bundle contains the built executables and passes ad-hoc code-signature verification.
- [x] Only `Dtc.app` is installed; the standalone backend binary is not installed and PATH is not modified.
- [x] README documents the install command, default destination, and optional destination argument.
- [x] The repository check script runs the new install test, and `./scripts/check.sh` passes.

## Out of Scope

- Developer ID signing, notarization, or DMG packaging.
- Installing the standalone `dtc` backend binary or modifying PATH.
- Launching the app after install or handling a running app process.
- Uninstall support or cross-platform installers.
- Creating missing destination directories.

## Further Notes

The existing build script and its test remain the build contract; the installer reuses the build script rather than duplicating build steps.
