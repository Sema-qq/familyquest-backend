package shop

import (
	"context"
	"encoding/json"
	"familyquest-backend/internal/api/http/controller"
	"familyquest-backend/internal/api/http/httpcontext"
	"familyquest-backend/internal/domain"
	"familyquest-backend/internal/domain/entity"
	"fmt"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"net/http"
)

type ProductCreator interface {
	Create(context.Context, entity.ShopProductCreateRequest) (entity.ShopProduct, error)
}
type ProductLister interface {
	List(context.Context, entity.UserID) ([]entity.ShopProduct, error)
}
type PurchaseCreator interface {
	Create(context.Context, entity.PurchaseRequest) (entity.WalletTransaction, error)
}
type PurchaseLister interface {
	List(context.Context, entity.UserID) ([]entity.WalletTransaction, error)
}
type PurchaseProcessor interface {
	Process(context.Context, entity.PurchaseActionRequest) (entity.WalletTransaction, error)
}
type PurchaseCompleter interface {
	Complete(context.Context, entity.PurchaseActionRequest) (entity.WalletTransaction, error)
}
type PurchaseCanceller interface {
	Cancel(context.Context, entity.PurchaseActionRequest) (entity.WalletTransaction, error)
}
type Responder interface {
	Error(http.ResponseWriter, error)
	Success(http.ResponseWriter, int, any)
}
type Validator interface {
	ValidateCreateProduct(createProductRequest) error
}
type Controller struct {
	creator          ProductCreator
	lister           ProductLister
	purchaseCreator  PurchaseCreator
	purchaseLister   PurchaseLister
	processor        PurchaseProcessor
	completer        PurchaseCompleter
	canceller        PurchaseCanceller
	responder        Responder
	validator        Validator
	toEntityMapper   toEntityMapper
	toProtocolMapper toProtocolMapper
}

func NewController(c ProductCreator, l ProductLister, pc PurchaseCreator, pl PurchaseLister, p PurchaseProcessor, co PurchaseCompleter, ca PurchaseCanceller, r Responder, v Validator) *Controller {
	return &Controller{c, l, pc, pl, p, co, ca, r, v, newToEntityMapper(), newToProtocolMapper()}
}
func (c *Controller) RegisterRoutes(r *mux.Router) {
	r.HandleFunc(controller.PathShopProducts, c.createProduct).Methods(http.MethodPost)
	r.HandleFunc(controller.PathShopProducts, c.listProducts).Methods(http.MethodGet)
	r.HandleFunc(controller.PathShopProductPurchase, c.createPurchase).Methods(http.MethodPost)
	r.HandleFunc(controller.PathShopPurchases, c.listPurchases).Methods(http.MethodGet)
	r.HandleFunc(controller.PathShopPurchaseProcessing, c.processPurchase).Methods(http.MethodPost)
	r.HandleFunc(controller.PathShopPurchaseComplete, c.completePurchase).Methods(http.MethodPost)
	r.HandleFunc(controller.PathShopPurchaseCancel, c.cancelPurchase).Methods(http.MethodPost)
}
func (c *Controller) createProduct(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(c.responder, w, r)
	if !ok {
		return
	}
	var req createProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.responder.Error(w, domain.ValidationError(fmt.Sprintf("can't unmarshal request: %v", err)))
		return
	}
	if err := c.validator.ValidateCreateProduct(req); err != nil {
		c.responder.Error(w, domain.ValidationError(err.Error()))
		return
	}
	result, err := c.creator.Create(r.Context(), c.toEntityMapper.mapCreate(req, user.ID))
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusCreated, c.toProtocolMapper.mapProduct(result))
}
func (c *Controller) listProducts(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(c.responder, w, r)
	if !ok {
		return
	}
	result, err := c.lister.List(r.Context(), user.ID)
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusOK, c.toProtocolMapper.mapProducts(result))
}
func (c *Controller) createPurchase(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(c.responder, w, r)
	if !ok {
		return
	}
	id, err := parseProductID(mux.Vars(r)["product_id"])
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	result, err := c.purchaseCreator.Create(r.Context(), entity.PurchaseRequest{UserID: user.ID, ProductID: id})
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusCreated, c.toProtocolMapper.mapPurchase(result))
}
func (c *Controller) listPurchases(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(c.responder, w, r)
	if !ok {
		return
	}
	result, err := c.purchaseLister.List(r.Context(), user.ID)
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusOK, c.toProtocolMapper.mapPurchases(result))
}
func (c *Controller) processPurchase(w http.ResponseWriter, r *http.Request) {
	c.action(w, r, c.processor.Process)
}
func (c *Controller) completePurchase(w http.ResponseWriter, r *http.Request) {
	c.action(w, r, c.completer.Complete)
}
func (c *Controller) cancelPurchase(w http.ResponseWriter, r *http.Request) {
	c.action(w, r, c.canceller.Cancel)
}
func (c *Controller) action(w http.ResponseWriter, r *http.Request, fn func(context.Context, entity.PurchaseActionRequest) (entity.WalletTransaction, error)) {
	user, ok := currentUser(c.responder, w, r)
	if !ok {
		return
	}
	id, err := parsePurchaseID(mux.Vars(r)["purchase_id"])
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	result, err := fn(r.Context(), entity.PurchaseActionRequest{UserID: user.ID, TransactionID: id})
	if err != nil {
		c.responder.Error(w, err)
		return
	}
	c.responder.Success(w, http.StatusOK, c.toProtocolMapper.mapPurchase(result))
}
func currentUser(responder Responder, w http.ResponseWriter, r *http.Request) (entity.User, bool) {
	user, ok := httpcontext.UserFromRequest(r)
	if !ok {
		responder.Error(w, domain.AuthorizationError())
	}
	return user, ok
}
func parseProductID(value string) (entity.ShopProductID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return entity.ShopProductID{}, domain.ValidationError("invalid product_id")
	}
	return entity.ShopProductID(id), nil
}
func parsePurchaseID(value string) (entity.WalletTransactionID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return entity.WalletTransactionID{}, domain.ValidationError("invalid purchase_id")
	}
	return entity.WalletTransactionID(id), nil
}
