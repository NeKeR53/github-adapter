# GitHub Adapter

GitHub Adapter lets clients that expect GitHub CLI semantics operate repositories hosted by different Git providers.

## Language

**`ga`**:
The control command used to configure which Git provider serves a repository.
_Avoid_: Runtime provider CLI, Git command

**Compatibility CLI**:
The `gh`-named interface presented to clients, regardless of the selected Git provider.
_Avoid_: Native CLI, `ga`

**Command Surface**:
The complete set of commands, arguments, inputs, outputs, and failure cases accepted by the Compatibility CLI. Covering the Command Surface does not imply that every Git Provider offers every capability.
_Avoid_: Feature parity

**Compatibility Contract**:
The versioned, provider-neutral definition of the GitHub CLI behavior that a Provider Adapter promises to reproduce, including commands, arguments, environment, standard streams, signals, and exit statuses.
_Avoid_: GitHub documentation, provider API

**Provider Adapter**:
An executable that implements the Compatibility Contract for one Git Provider.
_Avoid_: Git Provider, Native CLI

**Custom Provider**:
A user-declared Git Provider associated with the name of a Provider Adapter executable available through `PATH`. Its declarer is responsible for the adapter's compliance with the Compatibility Contract.
_Avoid_: Built-in provider, detected CLI

**Available Provider**:
A configured Git Provider whose required executable names can currently be resolved through `PATH`.
_Avoid_: Active Provider, installed provider

**Unavailable Provider**:
A configured Git Provider whose required executable cannot be resolved through `PATH`. Selecting it produces an explicit failure and never falls back to another provider.
_Avoid_: Unsupported Capability

**Provider Session**:
The authenticated state used to access a Git Provider. It belongs to the Provider Adapter or its underlying native CLI; `ga` never stores provider credentials.
_Avoid_: `ga` session, provider selection

**Unsupported Capability**:
A valid Compatibility CLI request whose underlying collaboration feature does not exist for the Active Provider. It produces an explicit, stable failure instead of simulated success or fallback to another provider.
_Avoid_: Unsupported command, provider error

**Git Provider**:
A Git hosting service offering repository collaboration features. The supported set is GitHub, GitLab, and user-declared custom services.
_Avoid_: Git remote, Git client

**Active Provider**:
The Git Provider selected for the current repository, resolved from its Repository Selection or the Global Default.
_Avoid_: Installed provider, detected provider

**Repository Selection**:
The explicit provider choice attached to one repository. It takes precedence over the Global Default and is never changed automatically from remotes or installed executables.
_Avoid_: Local provider

**Global Default**:
The provider choice used when a repository has no Repository Selection.
_Avoid_: Global provider
