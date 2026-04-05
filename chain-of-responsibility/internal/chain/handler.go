package chain

type Handler interface {
	SetNext(next Handler) Handler
	Handle(ctx *Context) error
}

type BaseHandler struct {
	next Handler
}

func (b *BaseHandler) SetNext(next Handler) Handler {
	b.next = next
	return next
}

func (b *BaseHandler) CallNext(ctx *Context) error {
	if b.next == nil {
		return nil
	}
	return b.next.Handle(ctx)
}
