# AstroController

- Read docs/DEVELOPMENT_PLAN.md, docs/SAFETY.md and docs/ACCEPTANCE.md first.
- v0.6.2 keeps Demo and desktop Inspect on loopback. Android Inspect permits only a manually confirmed CG-5 version and position scan over the verified SkyPortal Wi-Fi route. The separate Android Zero Check build has narrow user authorization for one on-site confirmation per run on this same CG-5. Verify both MC versions as 5.07 on one connection before sending one fixed manual zero per axis (RA then DEC). Abort on any failure. Keep motion UNKNOWN even with both replies. No tracking writes, movement, other device traffic or automatic retries. Development and automated tests must never contact physical addresses.
- Keep HTTP, browser and OS code out of core. Route all motion through the same safety supervisor. Use injected time in safety tests.
- Keep Chinese and English UI strings together. Run gofmt, go test ./..., race tests where supported and npm run test:e2e. Report actual platforms and remaining hardware gates.
