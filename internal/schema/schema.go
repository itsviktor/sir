package schema

type Table struct {
	Name      string
	Columns   map[string]*Column
	PKColumns []*Column
}

func NewTable(name string, columns map[string]*Column) *Table {
	var PKColumns []*Column
	for _, column := range columns {
		if column.Type.PrimaryKey {
			PKColumns = append(PKColumns, column)
		}
	}

	return &Table{
		Name:      name,
		Columns:   columns,
		PKColumns: PKColumns,
	}
}

type Column struct {
	Name         string
	Type         *Type
	DefaultValue *string
}

func NewColumn(name, typeName string, notNull, primaryKey bool, defaultValue *string) *Column {
	return &Column{
		Name: name,
		Type: &Type{
			Name:       typeName,
			NotNull:    notNull,
			PrimaryKey: primaryKey,
		},
		DefaultValue: defaultValue,
	}
}

type Type struct {
	Name       string
	NotNull    bool
	PrimaryKey bool
}
