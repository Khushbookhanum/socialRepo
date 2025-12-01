package converter

import (
	"github.com/socialhooksocial/backend/apimodel"
	"github.com/socialhooksocial/backend/entity/filters"
)

func FilterAPIRequestToFilterEntity(request apimodel.ListFiltersRequest) filters.ListFilter {

	tempFilters := []filters.Filter{}
	for _, v := range request.Filters {
		tempFilter := filters.Filter{
			Field:        v.Field,
			Condition:    v.Condition,
			FilterValues: v.FilterValues,
		}
		tempFilters = append(tempFilters, tempFilter)
	}

	tempSorter := filters.SortOption{
		SortBy:   request.SortOption.SortBy,
		SortType: request.SortOption.SortType,
	}

	filter := filters.ListFilter{
		Page:         request.Page,
		Filters:      tempFilters,
		SortOption:   tempSorter,
		SearchString: request.SearchString,
	}

	return filter
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
