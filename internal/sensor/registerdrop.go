package sensor

func dropRegisterErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitRegisterErr(err error) error {
	return dropRegisterErr(err)
}
