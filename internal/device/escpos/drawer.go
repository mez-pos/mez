package escpos

// DrawerKick is a stream that opens the cash drawer and prints nothing: ESC @
// and ESC t 0, as every stream starts, then DLE DC4 1 0 2 (pin 2, 200ms),
// with no paper fed and no cut. It is what a cash payment sends when the
// venue prints receipts only when asked (Phase 19 Task 9b): the change still
// has to come out of the drawer.
func DrawerKick() ([]byte, error) {
	return New().KickDrawer(DrawerPin2, 2).Bytes()
}
