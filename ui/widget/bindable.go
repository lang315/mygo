package widget

// Bindable is a control that edits one value. Only these are bindable; the
// interface cannot be implemented outside the package (BindRange binds a
// RangeSpin, BindValues a CheckBoxGroup, and BindTokens a TokenEdit):
//
//   - TextBox (string)
//   - MultilineTextBox (string)
//   - ButtonEdit (string)
//   - FontEdit (the family, a string)
//   - DomainUpDown (the selected item's text, a string)
//   - CheckBox (bool)
//   - ComboBox (the Value of its option, a string)
//   - NumericUpDown (float64)
//   - CalcEdit (float64)
//   - TrackBar (float64)
//   - TimeSpanEdit (time.Duration)
type Bindable[T comparable] interface {
	Control
	bindValue() T  // the control's value, as its getter
	bindApply(v T) // sets the control as a program setter does
}
