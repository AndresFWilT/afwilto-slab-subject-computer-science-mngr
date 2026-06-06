package domain

import "fmt"

// MaxOrder caps the tree order to prevent excessively large payloads.
const MaxOrder = 20

// Order is the Bayer-McCreight minimum degree t.
// A non-root node holds between t and 2t keys; the node splits when it exceeds 2t.
type Order struct{ value int }

func NewOrder(t int) (Order, error) {
	if t < 1 || t > MaxOrder {
		return Order{}, fmt.Errorf("%w: got %d, must be 1..%d", ErrInvalidOrder, t, MaxOrder)
	}
	return Order{value: t}, nil
}

func (o Order) Value() int    { return o.value }
func (o Order) MaxKeys() int  { return 2 * o.value }
func (o Order) MinKeys() int  { return o.value }
