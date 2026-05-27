package reflect

import (
	"reflect"
)

func toRT(t Type) reflect.Type { _ = "STUB: not implemented"; return *new(reflect.Type) }

func toRTs(t []Type) []reflect.Type { _ = "STUB: not implemented"; return nil }

func toT(t reflect.Type) Type { _ = "STUB: not implemented"; return *new(Type) }

func toRV(v Value) reflect.Value { _ = "STUB: not implemented"; return *new(reflect.Value) }

func toRVs(v []Value) []reflect.Value { _ = "STUB: not implemented"; return nil }

func toV(v reflect.Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func toVs(v []reflect.Value) []Value { _ = "STUB: not implemented"; return nil }

func toRSFs(v []StructField) []reflect.StructField { _ = "STUB: not implemented"; return nil }

func toRSF(v StructField) reflect.StructField {
	_ = "STUB: not implemented"
	return *new(reflect.StructField)
}

func toSF(v reflect.StructField) StructField { _ = "STUB: not implemented"; return *new(StructField) }

func toM(v reflect.Method) Method { _ = "STUB: not implemented"; return *new(Method) }

func toRSC(v SelectCase) reflect.SelectCase {
	_ = "STUB: not implemented"
	return *new(reflect.SelectCase)
}

func toRSCs(v []SelectCase) []reflect.SelectCase { _ = "STUB: not implemented"; return nil }
