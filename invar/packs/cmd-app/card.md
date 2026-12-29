# goutils/cmd-app

Select this pack for github.com/LiangNing7/goutils v1.3.0. Supply binary and service. Choose daemon-two-phase for a context-aware server, oneshot-command for one Execute call. Keep main and app/server.go intact. Fill the outer options and internal configuration, execution and resource lifecycle. Always propagate failures before Run exits. Review the application reference and test startup, invalid flags and shutdown as separate processes.

The v1.3.0 tag has no manifest. Pin this collection separately. Remove alternate imports and unverified replacements. Use go/cmd-app for a standalone service.

Use an importable service name starting with a letter. Separators normalize away in the package name. Choose distinct service and binary paths across commands. Startup rollback preserves both the acquisition error and any cleanup errors.
