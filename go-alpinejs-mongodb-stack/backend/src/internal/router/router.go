package router

import (
	"backend/src/internal/date"
	"backend/src/internal/docsviewer"
	"backend/src/internal/health"
	"backend/src/internal/history"
	"backend/src/internal/login"
	"backend/src/internal/logout"
	"backend/src/internal/management/cart"
	"backend/src/internal/management/permissions"
	"backend/src/internal/management/product"
	"backend/src/internal/management/purchase"
	"backend/src/internal/management/role"
	"backend/src/internal/management/stripe_keys"
	"backend/src/internal/management/stripe_webhook"
	"backend/src/internal/management/user"
	"backend/src/internal/middleware"
	"backend/src/internal/register"
	"backend/src/internal/session"
	"github.com/gorilla/mux"
	"net/http"
)

func SetupRoutes() http.Handler {
	router := mux.NewRouter()

	// Public routes
	router.HandleFunc("/health", health.HealthHandler).Methods("GET")
	router.HandleFunc("/date", date.DateHandler).Methods("GET")
	router.HandleFunc("/register", register.RegisterHandler).Methods("POST")
	router.HandleFunc("/login", login.LoginHandler).Methods("POST")
	router.HandleFunc("/logout", logout.LogoutHandler).Methods("POST")

	router.HandleFunc("/products", product.GetAllProducts).Methods("GET")
	router.HandleFunc("/products/count", product.GetNumberOfActiveProductsInStore).Methods("GET")
	router.HandleFunc("/products/view", product.GetInfoAboutProductByID).Methods("GET")

	// Protected routes
	protected := mux.NewRouter()
	protected.HandleFunc("/docs", docsviewer.DocsViewer).Methods("GET")
	protected.HandleFunc("/role", session.RoleCheckHandler).Methods("GET")
	protected.HandleFunc("/session", session.SessionStatus).Methods("GET")
	protected.HandleFunc("/sessions/list", session.ListSessionsHandler).Methods("GET")
	protected.HandleFunc("/sessions/revoke", session.RevokeSessionHandler).Methods("POST")
	protected.HandleFunc("/history", history.LoginHistoryHandler).Methods("GET")

	// Shopping Cart routes
	protected.HandleFunc("/cart", cart.GetCart).Methods("GET")
	protected.HandleFunc("/cart/add", cart.AddItemToCart).Methods("POST")
	protected.HandleFunc("/cart/update", cart.UpdateItemInCart).Methods("PUT")
	protected.HandleFunc("/cart/remove", cart.RemoveItemFromCart).Methods("DELETE")
	protected.HandleFunc("/cart/toggle", cart.ToggleCartItemActive).Methods("PATCH")
	protected.HandleFunc("/cart/clear", cart.ClearCart).Methods("DELETE")
	protected.HandleFunc("/cart/history", cart.GetCartHistory).Methods("GET")
	protected.HandleFunc("/cart/checkout", cart.CheckoutProducts)
	router.HandleFunc("/cart/success", cart.CheckoutSuccessHandler)

	protected.HandleFunc("/roles", role.GetAllRolesHandler).Methods("GET")
	protected.HandleFunc("/roles/full", role.GetAllRolesWithPermissionsHandler).Methods("GET")
	protected.HandleFunc("/roles", role.AddRoleHandler).Methods("POST")
	protected.HandleFunc("/roles", role.UpdateRoleHandler).Methods("PATCH")
	protected.HandleFunc("/roles", role.DeleteRoleHandler).Methods("DELETE")

	protected.HandleFunc("/permissions", permissions.GetAllPermissionsHandler).Methods("GET")
	protected.HandleFunc("/permissions", permissions.AddPermissionHandler).Methods("POST")
	protected.HandleFunc("/permissions", permissions.UpdatePermissionHandler).Methods("PATCH")
	protected.HandleFunc("/permissions", permissions.RemovePermissionHandler).Methods("DELETE")

	protected.HandleFunc("/users/me", user.GetCurrentUserHandler).Methods("GET")
	protected.HandleFunc("/users/me", user.UpdateCurrentUserHandler).Methods("PATCH")
	protected.HandleFunc("/users/me/password", user.UpdateUserPasswordHandler).Methods("POST")
	protected.HandleFunc("/users/me/history", user.GetCurrentUserHistoryHandler).Methods("GET")
	protected.HandleFunc("/users", user.ListUsersHandler).Methods("GET")
	protected.HandleFunc("/users/{id}", user.GetUserHandler).Methods("GET")
	protected.HandleFunc("/users/{id}/full", user.GetUserFullProfileHandler).Methods("GET")
	protected.HandleFunc("/users/{id}", user.AdminUpdateUserProfileHandler).Methods("PATCH")
	protected.HandleFunc("/users/{id}/roles", user.AdminUpdateUserRolesHandler).Methods("PATCH")
	protected.HandleFunc("/users/{id}/password/reset", user.AdminResetUserPasswordHandler).Methods("POST")

	protected.HandleFunc("/products", product.AddProduct).Methods("POST")
	protected.HandleFunc("/products", product.UpdateProduct).Methods("PATCH")
	protected.HandleFunc("/products", product.DeleteProduct).Methods("DELETE")
	protected.HandleFunc("/products/history", product.GetHistoryByID).Methods("GET")

	protected.HandleFunc("/stripe/keys/public/add", stripe_keys.AddPublicKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/private/add", stripe_keys.AddPrivateKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/public/delete", stripe_keys.DeletePublicKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/private/delete", stripe_keys.DeletePrivateKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/public/activate", stripe_keys.ActivatePublicKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/private/activate", stripe_keys.ActivatePrivateKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/public/deactivate", stripe_keys.DeactivatePublicKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys/private/deactivate", stripe_keys.DeactivatePrivateKeyHandler).Methods("POST")
	protected.HandleFunc("/stripe/keys", stripe_keys.ShowKeysHandler).Methods("GET")
	protected.HandleFunc("/stripe/keys/public", stripe_keys.GetActivePublicKeyHandler).Methods("GET")

	protected.HandleFunc("/stripe/webhook/add", stripe_webhook.AddWebhookHandler).Methods("POST")
	protected.HandleFunc("/stripe/webhook/activate", stripe_webhook.ActivateWebhookHandler).Methods("POST")
	protected.HandleFunc("/stripe/webhook/list", stripe_webhook.ListWebhooksHandler).Methods("GET")
	protected.HandleFunc("/stripe/webhook", cart.StripeWebhook)

	// User: list own purchases
	protected.HandleFunc("/purchases/me", purchase.PaginatedUsersPurchasesHandler)

	// Admin: list users with latest purchases
	protected.HandleFunc("/purchases/users", purchase.PaginatedUsersWithPurchasesHandler)

	// Admin: list purchases for a specific user
	protected.HandleFunc("/purchases/user", purchase.PaginatedPurchasesHandler)

	// Apply authentication middleware to protected routes
	protectedHandler := middleware.IsUserLoggedInMiddleware(protected)

	// Combine public and protected routes
	router.PathPrefix("/").Handler(protectedHandler)

	// Global middleware
	chain := []middleware.Middleware{
		middleware.WithJSONHeaders,
		middleware.WithMetricsAndLogging(),
		middleware.UserContext,
	}

	return middleware.Chain(router, chain...)
}
