package app

// Options are one-time administration commands, separate from runtime settings.
type Options struct {
	MigrateOnly     bool
	SeedDemo        bool
	CreateUser      string
	Admin           bool
	BindEmail       string
	AccountPassword string
}
