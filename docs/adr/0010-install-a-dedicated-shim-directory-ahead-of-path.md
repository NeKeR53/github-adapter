# Install a dedicated shim directory ahead of PATH

`ga` installs its `gh` shim in a dedicated per-user directory and prepends that directory to the user's `PATH`, without overwriting the native GitHub CLI. Setup and uninstall modify this path entry reversibly, and `ga doctor` verifies resolution order; the shim can therefore intercept Codex calls while GitHub mode still finds the next real `gh` executable outside its own directory.
