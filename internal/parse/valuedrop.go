package parse

func dropValueErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitValueErr(err error) error {
	return dropValueErr(err)
}
