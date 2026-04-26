package orderedmap

/*
#cgo LDFLAGS: -L. -lorderedmap -lstdc++ -Wl,-rpath=./lib
#include <stdlib.h>

typedef struct OrderedMap OrderedMap;

OrderedMap* ordered_map_create();
void ordered_map_destroy(OrderedMap* m);
void ordered_map_set(OrderedMap* m, const char* key, int value);
int ordered_map_get(OrderedMap* m, const char* key, int* out);
void ordered_map_delete(OrderedMap* m, const char* key);
int ordered_map_size(OrderedMap* m);
*/
import "C"

import (
	"runtime"
	"sync"
	"unsafe"
)

type OrderedMap struct {
	ptr *C.OrderedMap
	mu  sync.RWMutex
}

// New cria a instância e registra finalizer
func New() *OrderedMap {
	m := &OrderedMap{
		ptr: C.ordered_map_create(),
	}
	runtime.SetFinalizer(m, (*OrderedMap).finalize)
	return m
}

// finalize garante liberação mesmo se esquecer Close()
func (m *OrderedMap) finalize() {
	m.Close()
}

// Close permite liberar explicitamente (recomendado em recursos críticos)
func (m *OrderedMap) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.ptr != nil {
		C.ordered_map_destroy(m.ptr)
		m.ptr = nil
	}
}

// =====================
// API segura
// =====================

func (m *OrderedMap) Set(key string, value int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	C.ordered_map_set(m.ptr, cKey, C.int(value))
}

func (m *OrderedMap) Get(key string) (int, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	var out C.int
	ok := C.ordered_map_get(m.ptr, cKey, &out)

	return int(out), ok == 1
}

func (m *OrderedMap) Delete(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	C.ordered_map_delete(m.ptr, cKey)
}

func (m *OrderedMap) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return int(C.ordered_map_size(m.ptr))
}
