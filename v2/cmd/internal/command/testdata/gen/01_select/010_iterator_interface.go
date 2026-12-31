package selects

type SelectIteratorInterfaceQuery struct {
	Orders OrderIterator `rel:"orders o"`
}
