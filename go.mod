module github.com/HuskerMinion/techo5-skin-harbor

go 1.27.0

require github.com/HuskerMinion/techo5/echod v0.0.0

// Until skin1 is in a TECHO5 release, build against a local TECHO5 checkout.
replace github.com/HuskerMinion/techo5/echod => ../../worktrees/techo5/feat-skins/echod
