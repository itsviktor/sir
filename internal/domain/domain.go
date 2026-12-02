package domain

type Domain struct {
	Name             string
	OriginalFilename string
	Queries          []*Query
}

type QueryKind string

const (
	QueryOne    QueryKind = "one"
	QueryMany   QueryKind = "many"
	QueryScalar QueryKind = "scalar"
)

type Query struct {
	Name         string
	Kind         QueryKind
	Text         string
	ParamAliases []*QueryParamAlias
	FilePath     string
	StartLineNum int
}

type QueryParamAlias struct {
	ParamName string
	GoName    string
}
