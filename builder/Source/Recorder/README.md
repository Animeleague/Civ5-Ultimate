# Sync Check recorder

This directory pins the standalone recorder sources used to generate the Test 14 player. The launcher and in-process log analysis use the files in the parent directory. Build the recorder with the explicit file list in the Builder scripts. Changing it changes the executable digest used to recognise previous installations.

The expected SHA-256 with Go 1.27.5 is `3690dfa473e74e140f1126830e6f771672935f4221ed50e21e4a53bc5d6eb1e6`.
