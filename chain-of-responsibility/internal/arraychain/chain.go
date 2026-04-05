package arraychain

type Handler interface {
	Handle(ctx *Context) error
}

type Chain struct {
	handlers []Handler
}

func NewChain(handlers ...Handler) *Chain {
	copied := make([]Handler, len(handlers))
	copy(copied, handlers)
	return &Chain{handlers: copied}
}

func (c *Chain) Use(handlers ...Handler) {
	c.handlers = append(c.handlers, handlers...)
}

func (c *Chain) Handle(ctx *Context) error {
	for _, handler := range c.handlers {
		if err := handler.Handle(ctx); err != nil {
			return err
		}
	}
	return nil
}
