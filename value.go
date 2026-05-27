package reflect

import (
	"unsafe"
)

func value_Copy(dst Value, src Value) int { _ = "STUB: not implemented"; return 0 }

func value_Append(v Value, args ...Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_AppendSlice(s, t Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Indirect(v Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_MakeChan(typ Type, buffer int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_MakeFunc(typ Type, fn func([]Value) []Value) Value {
	_ = "STUB: not implemented"
	return *new(Value)
}

func value_MakeMap(typ Type) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_MakeMapWithSize(typ Type, n int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_MakeSlice(typ Type, len, cap int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_New(typ Type) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_NewAt(typ Type, p unsafe.Pointer) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Select(cases []SelectCase) (int, Value, bool) {
	_ = "STUB: not implemented"
	return 0, *new(Value), false
}

func value_Zero(typ Type) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Addr(v Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Bool(v Value) bool { _ = "STUB: not implemented"; return false }

func value_Bytes(v Value) []byte { _ = "STUB: not implemented"; return nil }

func value_Call(v Value, in []Value) []Value { _ = "STUB: not implemented"; return nil }

func value_CallSlice(v Value, in []Value) []Value { _ = "STUB: not implemented"; return nil }

func value_CanAddr(v Value) bool { _ = "STUB: not implemented"; return false }

func value_CanSet(v Value) bool { _ = "STUB: not implemented"; return false }

func value_CanInterface(v Value) bool { _ = "STUB: not implemented"; return false }

func value_Cap(v Value) int { _ = "STUB: not implemented"; return 0 }

func value_Close(v Value) { _ = "STUB: not implemented"; return }

func value_Complex(v Value) complex128 { _ = "STUB: not implemented"; return 0 }

func value_Convert(v Value, typ Type) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Elem(v Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Field(v Value, i int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_FieldByIndex(v Value, i []int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_FieldByName(v Value, name string) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_FieldByNameFunc(v Value, fn func(string) bool) Value {
	_ = "STUB: not implemented"
	return *new(Value)
}

func value_Float(v Value) float64 { _ = "STUB: not implemented"; return 0 }

func value_Index(v Value, i int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Int(v Value) int64 { _ = "STUB: not implemented"; return 0 }

func value_Interface(v Value) interface{} { _ = "STUB: not implemented"; return nil }

func value_InterfaceData(v Value) [2]uintptr { _ = "STUB: not implemented"; return nil }

func value_IsNil(v Value) bool { _ = "STUB: not implemented"; return false }

func value_IsValid(v Value) bool { _ = "STUB: not implemented"; return false }

func value_Kind(v Value) Kind { _ = "STUB: not implemented"; return *new(Kind) }

func value_Len(v Value) int { _ = "STUB: not implemented"; return 0 }

func value_MapIndex(v Value, key Value) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_MapKeys(v Value) []Value { _ = "STUB: not implemented"; return nil }

func value_MapRange(v Value) *MapIter { _ = "STUB: not implemented"; return nil }

func value_Method(v Value, i int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_MethodByName(v Value, name string) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_NumField(v Value) int { _ = "STUB: not implemented"; return 0 }

func value_NumMethod(v Value) int { _ = "STUB: not implemented"; return 0 }

func value_OverflowComplex(v Value, c complex128) bool { _ = "STUB: not implemented"; return false }

func value_OverflowFloat(v Value, f float64) bool { _ = "STUB: not implemented"; return false }

func value_OverflowInt(v Value, i int64) bool { _ = "STUB: not implemented"; return false }

func value_OverflowUint(v Value, u uint64) bool { _ = "STUB: not implemented"; return false }

func value_Pointer(v Value) uintptr { _ = "STUB: not implemented"; return 0 }

func value_Recv(v Value) (Value, bool) { _ = "STUB: not implemented"; return *new(Value), false }

func value_Send(v Value, x Value) { _ = "STUB: not implemented"; return }

func value_Set(v Value, x Value) { _ = "STUB: not implemented"; return }

func value_SetBool(v Value, b bool) { _ = "STUB: not implemented"; return }

func value_SetBytes(v Value, b []byte) { _ = "STUB: not implemented"; return }

func value_SetCap(v Value, i int) { _ = "STUB: not implemented"; return }

func value_SetComplex(v Value, c complex128) { _ = "STUB: not implemented"; return }

func value_SetFloat(v Value, f float64) { _ = "STUB: not implemented"; return }

func value_SetInt(v Value, i int64) { _ = "STUB: not implemented"; return }

func value_SetLen(v Value, i int) { _ = "STUB: not implemented"; return }

func value_SetMapIndex(v Value, key Value, elem Value) { _ = "STUB: not implemented"; return }

func value_SetPointer(v Value, p unsafe.Pointer) { _ = "STUB: not implemented"; return }

func value_SetString(v Value, s string) { _ = "STUB: not implemented"; return }

func value_SetUint(v Value, u uint64) { _ = "STUB: not implemented"; return }

func value_Slice(v Value, i int, j int) Value { _ = "STUB: not implemented"; return *new(Value) }

func value_Slice3(v Value, i int, j int, k int) Value {
	_ = "STUB: not implemented"
	return *new(Value)
}

func value_String(v Value) string { _ = "STUB: not implemented"; return "" }

func value_TryRecv(v Value) (Value, bool) { _ = "STUB: not implemented"; return *new(Value), false }

func value_TrySend(v Value, x Value) bool { _ = "STUB: not implemented"; return false }

func value_Type(v Value) Type { _ = "STUB: not implemented"; return *new(Type) }

func value_Uint(v Value) uint64 { _ = "STUB: not implemented"; return 0 }

func value_UnsafeAddr(v Value) uintptr { _ = "STUB: not implemented"; return 0 }
