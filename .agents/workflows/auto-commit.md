# Workflow: End-of-Task Verify & Auto Commit

Run this workflow before concluding a development task:

1. **Full Verification Suite (0 Errors)**:
   ```sh
   ./.agents/scripts/verify.sh
   ```
2. **Write Commit Message**:
   - Write a descriptive conventional commit message (`type: subject`) to `.agents/scripts/COMMIT_MSG`.
3. **Execute Auto Commit**:
   ```sh
   bash .agents/scripts/auto_commit.sh
   ```
   This commits staged changes, cleans up `COMMIT_MSG`, and updates `hot-reload.key` so `air` reloads cleanly.
4. **Never Push Automatically**:
   - Only run `git push` if the user explicitly asks to push.
