# Support one pinned gh contract at a time

Each `ga` release targets one explicit GitHub CLI version and supports only that current Compatibility Contract. Provider Adapters implicitly target the contract shipped by the installed `ga`; they declare no version and receive no backward-compatibility layer. Updating `ga` may therefore require updating adapters, while deriving behavior dynamically from whichever `gh` happens to be installed would make conformance neither reproducible nor certifiable. GitHub mode remains a transparent pass-through to the real installed `gh`.
