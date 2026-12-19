# AstroController

- Read docs/DEVELOPMENT_PLAN.md, docs/SAFETY.md and docs/ACCEPTANCE.md first.
- v0.5.0 includes Demo and isolated Inspect diagnostics. Both are loopback only. No physical device traffic, motion opcodes, LAN access or automatic motion recovery. Never test against a physical address.
- Keep HTTP, browser and OS code out of core. Route all motion through the same safety supervisor. Use injected time in safety tests.
- Keep Chinese and English UI strings together. Run gofmt, go test ./..., race tests where supported and npm run test:e2e. Report actual platforms and remaining hardware gates.
