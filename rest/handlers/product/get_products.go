package product

import (
	"net/http"

	"ecommerce/util"
)

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	productLst, err := h.svc.List()
	if err != nil{
		util.SendError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	util.SendData(w, http.StatusOK, productLst)
}
