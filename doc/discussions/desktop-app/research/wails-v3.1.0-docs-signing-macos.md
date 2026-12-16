## macOS Code Signing

### Prerequisites

- Apple Developer Account ($99/year)
- Developer ID Application certificate
- For a macOS keychain identity: Xcode Command Line Tools installed
- For portable signing: an exported RSA PKCS#12 identity; no Apple signing tools are required

### Portable signing with Wake

Wake reads `wails.yaml` directly. It does not execute Taskfiles. Configure an
exported Developer ID identity and App Store Connect team API key:

```yaml
darwin:
  signing:
    certificate: signing/developer-id.p12
    credential: APPLE_CERT_PASSWORD
    timestamp_server: https://timestamp.digicert.com
  notarization:
    api_key: signing/AuthKey.p8
    key_id: ABCDEFGHIJ
    issuer_id: 00000000-0000-0000-0000-000000000000
```

`credential` names the environment variable holding the certificate password.
Keep both private-key files outside version control. Enable signing and
notarization in the release profile described in the
[YAML build guide](/experimental/yaml-builds/).

The portable signer supports 64-bit Intel and Apple Silicon Mach-O files,
universal binaries, canonical app bundles with nested code, frameworks and
UDIF DMGs below 4 GiB. It rejects unsupported layouts before publishing an
output. Ad-hoc signing uses `identity: "-"` and cannot be notarized. PKCS#12
identities may use AES/PBKDF2 or legacy 3DES encryption; RC2 exports require
re-exporting with a supported cipher.

Portable notarized signatures require an explicit SHA-2 RFC 3161 timestamp
service. Legacy SHA-1 timestamp signatures are rejected. Team API submission
supports single uploads up to 5 GiB; individual API keys and multipart uploads
are not supported. Ticket verification and stapling use Apple's observed
service protocol with a pinned Apple Root G3, without `xcrun stapler`.
Gatekeeper remains the authority for distribution trust and revocation.

The following sections describe the existing macOS keychain workflow used by
legacy projects and by Wake configurations that select a keychain identity.

### Signing Identities

Check available signing identities:

```bash
security find-identity -v -p codesigning
```

Output:

```
Found 2 signing identities:

  Developer ID Application: Your Company (ABCD1234) [valid]
    Hash: ABC123DEF456...

  Apple Development: your@email.com (XYZ789) [valid]
    Hash: DEF789ABC123...
```

@note{type="tip"}
For distribution outside the App Store, you need a **Developer ID Application** certificate.

@end

### Configuration

Edit `build/darwin/Taskfile.yml` and set the signing variables:

```yaml
vars:
  SIGN_IDENTITY: "Developer ID Application: Your Company (TEAMID)"
  KEYCHAIN_PROFILE: "my-notarize-profile"
  ENTITLEMENTS: "build/darwin/entitlements.plist"
```

| Variable | Required | Description |
| --- | --- | --- |
| `SIGN_IDENTITY` | Yes | Your Developer ID (e.g., "Developer ID Application: Your Company (TEAMID)") |
| `KEYCHAIN_PROFILE` | For notarization | Keychain profile name with stored credentials |
| `ENTITLEMENTS` | No | Path to entitlements file |

Then run:

```bash
wails3 task darwin:sign           # Build, package, and sign
wails3 task darwin:sign:notarize  # Build, package, sign, and notarize
```

### Entitlements

Entitlements control what capabilities your app has access to. Wails apps typically need different entitlements for development vs production:

- **Development**: Requires JIT, unsigned memory, and debugging entitlements
- **Production**: Minimal entitlements (just network access)

Use the interactive setup wizard to generate both files:

```bash
wails3 entitlements
```

This creates:

- `build/darwin/entitlements.dev.plist` - For development builds
- `build/darwin/entitlements.plist` - For production/signed builds

**Presets available:**\

| Preset | Description |
| --- | --- |
| Development | JIT, unsigned memory, debugging, network |
| Production | Network only (minimal, most secure) |
| Both | Creates both dev and production files (recommended) |
| App Store | Sandbox enabled with network and file access |
| Custom | Choose individual entitlements |

@note{type="note"}
The `run` task in the darwin Taskfile uses `entitlements.dev.plist` automatically. The `sign` tasks use `entitlements.plist` for production builds.

@end

Then set `ENTITLEMENTS` in your Taskfile vars to point to the appropriate file.

### Notarization

Apple requires all distributed apps to be notarized.

@steps
### **Store your credentials in the keychain** (one-time setup). Either run `wails3 signing` (it prompts for these values and calls `notarytool` under the hood) or call `notarytool` directly:
```bash
xcrun notarytool store-credentials "my-notarize-profile" \
  --apple-id "your@email.com" \
  --team-id "ABCD1234" \
  --password "app-specific-password"
```

### **Set KEYCHAIN_PROFILE in your Taskfile** to match the profile name above.
### **Sign and notarize your app**:
```bash
wails3 task darwin:sign:notarize
```

### **Verify notarization**:
```bash
spctl --assess --verbose=2 bin/MyApp.app
```

@end

@note{type="note"}
Notarization typically takes 1-2 minutes. The ticket is automatically stapled to your app.

@end

## Windows Code Signing
