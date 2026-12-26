# Workflow: Add a New Notification Channel

1. **Backend Notifier (`server/core/notifier/`)**:
   - Implement the `Notifier` interface (`Send(ctx context.Context, event IncidentEvent, config map[string]any) error`).
   - Register the channel type in the notifier dispatcher.
   - Add unit tests using `httptest.NewServer` for webhook-based channels.
2. **Backend Validation (`server/modules/notifications/`)**:
   - Update channel type validation and test-send endpoint.
3. **Frontend UI (`web/src/views/notifications/`)**:
   - Add channel option, configuration fields, and "Send Test Notification" action.
4. **Verify**:
   - Run `./.agents/scripts/verify.sh`.
