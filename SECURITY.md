# Security Policy

## Security model

QRcody is designed to work **fully offline**:

- it makes no network requests;
- it includes no telemetry, analytics or accounts;
- it does not send content, images or projects to external servers;
- it stores projects, presets and settings in local files inside the system
  configuration folder.

The security perimeter mainly includes parsing of content, images (logo, textures,
masks), `.qrcody` projects, `.qrcodytheme` themes, packages and batch CSV files.

## Supported versions

| Version | Supported |
| --- | --- |
| 1.x | Yes |
| < 1.0 | No |

## Reporting a vulnerability

Do not open a public issue for a vulnerability. Use the **Report a vulnerability**
feature in the repository security settings (GitHub Security Advisories) when
available. Otherwise contact the maintainers privately.

Include, when possible:

- QRcody version and operating system;
- file or payload that reproduces the issue;
- reproduction steps;
- estimated impact;
- any proof of concept.

## What to expect

- Confirmation of receipt as soon as possible.
- Assessment of impact and severity.
- Updates when a fix or mitigation is available.
- Credit in the release, if desired.

## Good practices for QRcody users

- Open only projects, themes, packages and CSV files you trust.
- Do not load huge or untrusted images: the engine applies safety limits, but
  reasonable files are still preferable.
- Always verify the QR code before printing or distributing it.
