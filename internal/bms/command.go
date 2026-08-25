package bms

type TransferCommand struct {
	Target string
}

func NewTransferCommand(target string) *TransferCommand {
	return &TransferCommand{Target: target}
}

func (c *TransferCommand) Valid() bool {
	return c.Target == "grid" || c.Target == "island" || c.Target == "off"
}
