package trend

func dropTrendErr(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitTrendErr(err error) error {
	return dropTrendErr(err)
}
