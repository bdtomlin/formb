package formb

import "fmt"

func (fld *Field[T]) ValidateGt(num T) {
	if !(fld.Val() > num) {
		fld.AddError(fmt.Sprintf("must be greater than %v", num))
	}
}

func (fld *Field[T]) ValidateGtIf(num T, b bool) {
	if b {
		fld.ValidateGt(num)
	}
}

func (fld *Field[T]) ValidateGte(num T) {
	if !(fld.Val() >= num) {
		fld.AddError(fmt.Sprintf("must be %v or greater", num))
	}
}

func (fld *Field[T]) ValidateGteIf(num T, b bool) {
	if b {
		fld.ValidateGte(num)
	}
}

func (fld *Field[T]) ValidateLt(num T) {
	if !(fld.Val() < num) {
		fld.AddError(fmt.Sprintf("must be less than %v", num))
	}
}

func (fld *Field[T]) ValidateLtIf(num T, b bool) {
	if b {
		fld.ValidateLt(num)
	}
}

func (fld *Field[T]) ValidateLte(num T) {
	if !(fld.Val() <= num) {
		fld.AddError(fmt.Sprintf("must be %v or less", num))
	}
}

func (fld *Field[T]) ValidateLteIf(num T, b bool) {
	if b {
		fld.ValidateLte(num)
	}
}

func (fld *Field[T]) ValidateBetween(numlow T, numhi T) {
	if fld.Val() < numlow || fld.Val() > numhi {
		fld.AddError(fmt.Sprintf("must be between %v and %v", numlow, numhi))
	}
}

func (fld *Field[T]) ValidateBetweenIf(numlow T, numhi T, b bool) {
	if b {
		fld.ValidateBetween(numlow, numhi)
	}
}

func (fld *Field[T]) ValidateBetweenIncl(numlow T, numhi T) {
	if fld.HasErrors() {
		return
	}
	if fld.Val() <= numlow || fld.Val() >= numhi {
		fld.AddError(fmt.Sprintf("must be between %v and %v inclusive", numlow, numhi))
	}
}

func (fld *Field[T]) ValidateBetweenInclIf(numlow T, numhi T, b bool) {
	if b {
		fld.ValidateBetweenIncl(numlow, numhi)
	}
}
