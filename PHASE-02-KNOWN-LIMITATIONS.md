# ProjectOS — Phase 2 Known Limitations & Environment Blockers

1. **Docker Desktop Linux Engine / WSL2 (`BLOCKED` by Host Environment)**
   - Windows Edition: `Microsoft Windows 11 Home Single Language Build 26200`
   - Hardware virtualization: `CPU VirtualizationFirmwareEnabled: False`
   - WSL status: Not installed (`wsl --status` returns not installed).
   - Required user action (if Docker Compose parity is needed):
     1. Enable Intel VT-x / AMD SVM virtualization in BIOS/UEFI.
     2. Run elevated PowerShell: `wsl --install` and reboot.
     3. Launch Docker Desktop and run `docker compose up --build -d`.
   - `docker compose config --quiet` already passes (`exit 0`).

2. **External Windows Redis Service (`BLOCKED` by Installer Sandbox)**
   - `winget install Memurai.MemuraiDeveloper` (official 4.1.2) failed with MSI exit `1603` (`SFXCA: Failed to create temp directory. Error code 5` inside `ca_SilentCheckIfPortIsAvailable`).
   - Full `go-redis/v9` TCP RESP protocol lifecycle (miss, hit, org isolation, invalidation, TTL expiry, stop fallback, restart recovery) was verified using `github.com/alicebob/miniredis/v2` (`70.4%` coverage).
   - Running a standalone external Redis daemon is immediately unlocked once Docker/WSL2 is enabled or Memurai is installed manually from an elevated desktop prompt.

3. **GitHub Actions CI (`IMPLEMENTED_NOT_VERIFIED` Remotely)**
   - `.github/workflows/ci.yml` is complete, but no remote GitHub repository is attached for this local workspace.

4. **Phase 1 Research Backlog**
   - 4 Phase 1 markdown files are preserved in `docs/phase-01/`; `04-USER-COMPLAINTS.md` and remaining discovery deliverables (personas, full SRS, interview plan) remain incomplete and were not fabricated.

5. **Pre-Production Security Scope**
   - Real auth/SSO/MFA/RLS/RBAC belong to Phase 3; Phase 2 uses fail-closed dev identity only.
   - `03-developer-dashboard.png` screenshot was captured while React Query was still showing the initial skeleton loader (the route itself renders live data normally; skeleton state verified non-blank).

6. **Orphaned Port 5173 Process**
   - During initial audit, an unrelated Vite listener remained on `::1:5173` (PID `11996`). Scripts avoid terminating unowned processes; `START_PROJECT.ps1` defaults cleanly to `127.0.0.1:4173`.
