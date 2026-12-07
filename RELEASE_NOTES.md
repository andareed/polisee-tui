# Polisee TUI v0.2.1

Warn on load when a policy export lacks action definitions, so incomplete action data cannot be mistaken for a usable policy definition.

- An **Incomplete export — action definitions unavailable** warning opens automatically when a document contains actions with missing definitions. It counts affected actions and main policies and lists the owning rules and action IDs.
- Press Enter or Escape to continue browsing. A warning stays in the header; press **w** or click the warning to reopen its details.
- Reference-only actions such as `<ACTION DISABLED="false" ID="synthetic-reference"/>` display **Action definition unavailable** and explain that their behavior cannot be determined. IDs and declared Enabled/Disabled states remain visible, with Diagnostics on or off.
- Disabled references are also flagged. Named actions without parameters remain valid. A complete replacement clears the warning; a failed open preserves the current document and its warning. Reloading an incomplete export warns again.
- Uses polisee-lib v0.3.0 for shared detection in both `POLICY_FOLDER` and `RULES` exports.

## Missing action data: cause still to be identified

The cause of the missing action data in EyeSight's diagnostic (tech-support) output still needs to be identified. An action reference alone does not establish whether definitions were omitted from the diagnostic bundle or another export/extraction step failed. This release warns about the incomplete data; it does not recover the missing definitions or determine what those actions do. Check the bundle for action definitions or obtain a complete policy export before relying on the affected action details.

## Downloads

Linux x86-64 and Windows x86-64. The Linux executable has no glibc or dynamic-loader dependency. Run `polisee-tui` from a UTF-8 terminal; `--version` reports `0.2.1`. The compiled engine is included, so downloads require no library checkout or GitHub credentials. Source builds require the adjacent private polisee-lib repository.

Windows executables are unsigned and cross-compiled, without Windows runtime testing.

Each archive includes `BUILDINFO.json` with exact committed source revisions, `VERSION`, and a runtime README. Verify downloads against `SHA256SUMS`. Only the reviewed synthetic demonstration is embedded; customer exports and local configuration are excluded.

## Validation

Checks, race tests, synthetic missing-action regression tests and the native terminal smoke passed. Regression coverage includes the automatic load warning, persistent header, disabled references, reopening, failed opens, reloads and complete replacements. Release binaries were built from clean Git exports without GitHub build runners. Linux version and complete/incomplete snapshot checks passed; Windows PE executable headers were verified.
