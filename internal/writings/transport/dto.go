package transport

type CreateWritingDTO struct {
	Name        string `json:"name" validate:"required,min=1,max=255"`
	Description string `json:"description" validate:"required,max=500"`
}

type UpdateWritingDTO struct {
	ID          string `json:"id" validate:"required,uuid"`
	Name        string `json:"name" validate:"omitempty,min=1,max=255"`
	Description string `json:"description" validate:"omitempty,max=500"`
}

type UpdateWritingStatusDTO struct {
	ID string `json:"id" validate:"required,uuid"`
}

type DeleteWritingDTO struct {
	ID string `json:"id" validate:"required,uuid"`
}
