package event

import (
	"os"
	"sync"

	"github.com/WowoEngine/SawitDB-Go/internal/utils"
)

type DBEventHandler struct {
	log  *utils.Bulog
	file *os.File
	mu   sync.Mutex
}

func NewDBEventHandler(path string, bulog *utils.Bulog) (*DBEventHandler, error) {
	if path != "" {
		file, err := os.OpenFile(
			path,
			os.O_APPEND|os.O_CREATE|os.O_WRONLY,
			0644,
		)
		if err != nil {
			return nil, err
		}

		return &DBEventHandler{
			log:  bulog,
			file: file,
		}, err
	}

	return &DBEventHandler{
		log:  bulog,
		file: nil,
	}, nil
}

func (w *DBEventHandler) write(aql string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	line := aql + "\n"

	w.file.WriteString(line)
}

func (w *DBEventHandler) Close() error {
	return w.file.Close()
}
func (e *DBEventHandler) OnTableCreated(name string, index int, aql string) {
	e.log.Kabarin(map[string]interface{}{"OnTableCreated": name, "index": index, "aql": aql})
	if e.file != nil {
		e.write(aql)
	}

}
func (e *DBEventHandler) OnTableDropped(name string, index int, aql string) {
	e.log.Kabarin(map[string]interface{}{"OnTableDropped": name, "index": index, "aql": aql})
	if e.file != nil {
		e.write(aql)
	}
}
func (e *DBEventHandler) OnTableSelected(name string, data []map[string]interface{}, aql string) {
	e.log.Kabarin(map[string]interface{}{"OnTableSelected": name, "data": data, "aql": aql})
	if e.file != nil {
		e.write(aql)
	}
}
func (e *DBEventHandler) OnTableInserted(name string, data map[string]interface{}, aql string) {
	e.log.Kabarin(map[string]interface{}{"OnTableInserted": name, "data": data, "aql": aql})
	if e.file != nil {
		e.write(aql)
	}
}
func (e *DBEventHandler) OnTableDeleted(name string, data []map[string]interface{}, aql string) {
	e.log.Kabarin(map[string]interface{}{"OnTableDeleted": name, "data": data, "aql": aql})
	if e.file != nil {
		e.write(aql)
	}
}
func (e *DBEventHandler) OnTableUpdated(name string, data []map[string]interface{}, aql string) {
	e.log.Kabarin(map[string]interface{}{"OnTableUpdated": name, "data": data, "aql": aql})
	if e.file != nil {
		e.write(aql)
	}
}
