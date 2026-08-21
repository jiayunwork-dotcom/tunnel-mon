package export

var csvRowScratch []string

func shareCSVRow(v *[]string) *[]string {
	return v
}

func fillCSVRow(record []string) []string {
	csvRowScratch = make([]string, len(record))
	copy(csvRowScratch, record)
	out := shareCSVRow(&csvRowScratch)
	for i := range *out {
		(*out)[i] = ""
	}
	return *out
}
