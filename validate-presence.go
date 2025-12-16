package formb

func (fld *Field[T]) ValidatePresence() {
	if !fld.IsPresent() {
		fld.AddError("required")
	}
}

func (fld *Field[T]) ValidatePresenceIf(cond bool) {
	if cond {
		fld.ValidatePresence()
	}
}
