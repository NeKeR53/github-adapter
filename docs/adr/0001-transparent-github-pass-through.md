# Preserve native GitHub CLI behavior through transparent pass-through

When GitHub is the Active Provider, the Compatibility CLI delegates directly to the installed native `gh` process without interpreting its command. This preserves arguments, environment, standard streams, signals, exit status, extensions, unknown commands, and future `gh` behavior; reimplementing or selectively proxying GitHub commands would make complete and forward-compatible `gh` support unattainable.
