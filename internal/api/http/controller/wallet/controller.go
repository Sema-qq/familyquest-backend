package wallet

import (
	"context"
	"familyquest-backend/internal/api/http/controller"
	"familyquest-backend/internal/api/http/httpcontext"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"github.com/gorilla/mux"
	"net/http"
)

type WalletGetter interface {
	Get(context.Context, entity.UserID) (entity.Wallet, error)
}
type TransactionLister interface {
	List(context.Context, entity.UserID) ([]entity.WalletTransaction, error)
}
type Responder interface {
	Error(http.ResponseWriter, error)
	Success(http.ResponseWriter, int, any)
}
type Controller struct {
	getter    WalletGetter
	lister    TransactionLister
	responder Responder
	mapper    toProtocolMapper
}

func NewController(g WalletGetter, l TransactionLister, r Responder) *Controller {
	return &Controller{g, l, r, newToProtocolMapper()}
}
func (c *Controller) RegisterRoutes(r *mux.Router) {
	r.HandleFunc(controller.PathWallet, c.get).Methods(http.MethodGet)
	r.HandleFunc(controller.PathWalletTransactions, c.list).Methods(http.MethodGet)
}
func (c *Controller) get(w http.ResponseWriter, r *http.Request) {
	user, ok := httpcontext.UserFromRequest(r)
	if !ok {
		c.responder.Error(w, domain.AuthorizationError())
		return
	}
	result, err := c.getter.Get(r.Context(), user.ID)
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusOK, c.mapper.mapWallet(result))
}
func (c *Controller) list(w http.ResponseWriter, r *http.Request) {
	user, ok := httpcontext.UserFromRequest(r)
	if !ok {
		c.responder.Error(w, domain.AuthorizationError())
		return
	}
	result, err := c.lister.List(r.Context(), user.ID)
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusOK, c.mapper.mapTransactions(result))
}
