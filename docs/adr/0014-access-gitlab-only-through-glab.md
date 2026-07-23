# Access GitLab only through glab

The official GitLab adapter performs every provider operation through the `glab` executable available on `PATH`, including API gaps via `glab api`. It embeds no GitLab HTTP client and reads no GitLab token directly, keeping authentication, host selection, and network behavior under the native provider CLI as required by the adapter model. The adapter declares the minimum `glab` version required by the commands it actually uses; older versions fail explicitly and `ga doctor` reports the mismatch.
