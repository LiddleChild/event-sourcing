package inventory

type CreateCommand struct {
	ProductID string
	OnHand    uint
}

func Create(cmd CreateCommand) Inventory {
	return Inventory{
		ProductID: cmd.ProductID,
		OnHand:    cmd.OnHand,
		Reserved:  0,
		Version:   0,
	}
}
