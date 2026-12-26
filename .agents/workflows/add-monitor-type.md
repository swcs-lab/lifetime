# Workflow: Add a New Monitor Probe Type

1. **Backend Prober (`server/core/monitor/`)**:
   - Add probe implementation implementing the `Prober` interface (`Probe(ctx context.Context, target MonitorTarget) ProbeResult`).
   - Register the new type in the prober registry/factory.
   - Add unit tests in `server/core/monitor/` covering success, timeout, and error cases.
2. **Backend Validation (`server/modules/monitors/`)**:
   - Update monitor type enum/validation in `model/monitors.model.go` and `service/monitors.service.go`.
3. **Frontend UI (`web/src/views/monitors/`)**:
   - Add the new type option and type-specific config fields to the monitor form/modal.
4. **Verify**:
   - Run `./.agents/scripts/verify.sh`.
