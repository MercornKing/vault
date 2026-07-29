package command

import "fmt"

type LoginCommand struct {
	UI         UI
	flagFormat string
}

func (c *LoginCommand) doOIDCLogin(ctx interface{}, client interface{}) (string, error) {
	return "", nil
}

func (c *LoginCommand) Run(args []string) int {
	var ctx, client interface{}
	secret, err := c.doOIDCLogin(ctx, client)
	if err != nil {
		if c.flagFormat == "json" {
			c.UI.Error(fmt.Sprintf("{\"error\": %q}", err.Error()))
			return 1
		}
		return 1
	}
	_ = secret
	return 0
}

type UI interface {
	Error(string)
}
