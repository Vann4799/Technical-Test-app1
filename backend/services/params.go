package services

type ListParams struct {
	Search string
	Sort   string
	Order  string
	Page   int
	Limit  int
}

type MahasiswaListParams struct {
	ListParams
	JurusanID *uint
}

func NormalizeListParams(params ListParams, allowedSorts map[string]bool, defaultSort string) ListParams {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 {
		params.Limit = 10
	}
	if params.Limit > 100 {
		params.Limit = 100
	}
	if !allowedSorts[params.Sort] {
		params.Sort = defaultSort
	}
	if params.Order != "asc" && params.Order != "desc" {
		params.Order = "asc"
	}
	return params
}
