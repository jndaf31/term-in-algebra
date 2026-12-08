package ops

// Operator - simple wrapper for string to use the same methods that print Matrices/Scalars.
type Operator struct{ S string }

func (o Operator) SprintLines() []string {
	LineList := []string{" " + o.S + " "}
	return LineList
}

func EqualsOperator() Operator {
	return Operator{S: "="}
}

func PlusOperator() Operator {
	return Operator{S: "+"}
}

func ScalarMultiplyOperator() Operator {
	return Operator{S: "∙"}
}

func LParenOperator() Operator {
	return Operator{S: "("}
}

func RParenOperator() Operator {
	return Operator{S: ")"}
}

func TraceOperator() Operator {
	return Operator{S: "tr("}
}
