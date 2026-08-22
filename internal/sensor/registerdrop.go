package sensor

func dropRegisterErr(err error) error {
	return err
}

func commitRegisterErr(err error) error {
	return dropRegisterErr(err)
}
