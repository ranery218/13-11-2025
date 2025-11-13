package transporthttp

import "status-service/internal/domain/entities"

type CreateRequest struct {
	AddressList []string `json:"links"`
}

type CreateResponse struct {
	LinkList []entities.Link `json:"links"`
	EntryNumber int 	`json:"links_num"`
}

type GetRequest struct {
	EntryNumberList []int `json:"links_list"`
}

