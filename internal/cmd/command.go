package cmd

type Command interface {
	Name() string
	Description() string
	Execute() (int, error)
}
