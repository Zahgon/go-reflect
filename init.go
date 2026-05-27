package reflect

var (
	errTypeOf  = "runtime error: failed to get %s type by TypeOf"
	errValueOf = "runtime error: failed to get %s value by ValueOf"
)

// validateTypeOf validate interface{} layout and Kind.
func validateTypeOf() error { _ = "STUB: not implemented"; return nil }

// validateValueOf validate value layout and flag values.
func validateValueOf() error { _ = "STUB: not implemented"; return nil }

func validate() error { _ = "STUB: not implemented"; return nil }

func init() {
	if err := validate(); err != nil {
		panic(err)
	}
}
