package ops

type Result interface {
	String() string
	SprintLines() []string
}
