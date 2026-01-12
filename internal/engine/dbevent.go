package engine

type DBEvent interface {
	OnTableCreated(name string, index int, aql string)
	OnTableDropped(name string, index int, aql string)
	OnTableSelected(name string, data []map[string]interface{}, aql string)
	OnTableInserted(name string, data map[string]interface{}, aql string)
	OnTableDeleted(name string, data []map[string]interface{}, aql string)
	OnTableUpdated(name string, data []map[string]interface{}, aql string)
}
