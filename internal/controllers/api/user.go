package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hookline/hookline/internal/auth"
	ctx "github.com/hookline/hookline/internal/context"
	log "github.com/hookline/hookline/internal/logger"
	"github.com/hookline/hookline/internal/models"
	"github.com/jinzhu/gorm"
)

// ErrUsernameTaken is thrown when a user attempts to register a username that is taken.
var ErrUsernameTaken = errors.New("Username already taken")

// ErrEmptyUsername is thrown when a user attempts to register a username that is taken.
var ErrEmptyUsername = errors.New("No username provided")

// ErrEmptyRole is throws when no role is provided when creating or modifying a user.
var ErrEmptyRole = errors.New("No role specified")

// ErrInsufficientPermission is thrown when a user attempts to change an
// attribute (such as the role) for which they don't have permission.
var ErrInsufficientPermission = errors.New("Permission denied")

// userRequest is the payload which represents the creation of a new user.
type userRequest struct {
	Username               string `json:"username"`
	Password               string `json:"password"`
	Role                   string `json:"role"`
	OrganizationId         int64  `json:"organization_id"`
	PasswordChangeRequired bool   `json:"password_change_required"`
	AccountLocked          bool   `json:"account_locked"`
}

func (ur *userRequest) Validate(existingUser *models.User) error {
	switch {
	case ur.Username == "":
		return ErrEmptyUsername
	case ur.Role == "":
		return ErrEmptyRole
	}
	// Verify that the username isn't already taken. We consider two cases:
	// * We're creating a new user, in which case any match is a conflict
	// * We're modifying a user, in which case any match with a different ID is
	//   a conflict.
	possibleConflict, err := models.GetUserByUsername(ur.Username)
	if err == nil {
		if existingUser == nil {
			return ErrUsernameTaken
		}
		if possibleConflict.Id != existingUser.Id {
			return ErrUsernameTaken
		}
	}
	// If we have an error which is not simply indicating that no user was found, report it
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	return nil
}

// forViewer returns u as it may be shown to viewer. An API key is a full
// credential for its account, so it is only ever returned to the account
// itself; an administrator listing or editing other users gets it blanked.
func forViewer(u models.User, viewer models.User) models.User {
	if u.Id != viewer.Id {
		u.ApiKey = ""
	}
	return u
}

// Users contains functions to retrieve a list of existing users or create a
// new user. Users with the ModifySystem permission can view and create
// users. The scope of "all users" depends on the caller's role: a Super
// Admin (manage_organizations) sees/creates across every organization; an
// Org Admin (modify_system only) is scoped to their own organization.
func (as *Server) Users(w http.ResponseWriter, r *http.Request) {
	currentUser := ctx.Get(r, "user").(models.User)
	isSuperAdmin, err := currentUser.IsSuperAdmin()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	switch {
	case r.Method == "GET":
		var us []models.User
		if isSuperAdmin {
			us, err = models.GetUsers()
		} else {
			us, err = models.GetUsersByOrganization(currentUser.OrganizationId)
		}
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		for i := range us {
			us[i] = forViewer(us[i], currentUser)
		}
		JSONResponse(w, us, http.StatusOK)
		return
	case r.Method == "POST":
		ur := &userRequest{}
		err := json.NewDecoder(r.Body).Decode(ur)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		err = ur.Validate(nil)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		// Only a Super Admin may create another Super Admin. Without this
		// an Org Admin could mint an account that crosses every
		// organization boundary.
		if ur.Role == models.RoleSuperAdmin && !isSuperAdmin {
			JSONResponse(w, models.Response{Success: false, Message: ErrInsufficientPermission.Error()}, http.StatusForbidden)
			return
		}
		err = auth.CheckPasswordPolicy(ur.Password)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		hash, err := auth.GeneratePasswordHash(ur.Password)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		role, err := models.GetRoleBySlug(ur.Role)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		// An Org Admin may only create users within their own organization,
		// regardless of what organization_id was supplied in the request. A
		// Super Admin may target any organization; if none was supplied,
		// default to their own.
		targetOrgId := currentUser.OrganizationId
		if isSuperAdmin && ur.OrganizationId != 0 {
			if _, err := models.GetOrganization(ur.OrganizationId); err != nil {
				JSONResponse(w, models.Response{Success: false, Message: "Organization not found"}, http.StatusBadRequest)
				return
			}
			targetOrgId = ur.OrganizationId
		}
		user := models.User{
			Username:               ur.Username,
			Hash:                   hash,
			ApiKey:                 auth.GenerateSecureKey(auth.APIKeyLength),
			Role:                   role,
			RoleID:                 role.ID,
			OrganizationId:         targetOrgId,
			PasswordChangeRequired: ur.PasswordChangeRequired,
			AccountLocked:          ur.AccountLocked,
		}
		err = models.PutUser(&user)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, forViewer(user, currentUser), http.StatusOK)
		return
	}
}

// User contains functions to retrieve or delete a single user. Super Admins
// can view and modify any user in any organization. Org Admins
// (ModifySystem but not ManageOrganizations) can view and modify any user
// within their OWN organization, but not users belonging to other
// organizations. Otherwise, users may only view or delete their own
// account.
func (as *Server) User(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.ParseInt(vars["id"], 0, 64)
	currentUser := ctx.Get(r, "user").(models.User)
	hasSystem, err := currentUser.HasPermission(models.PermissionModifySystem)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	isSuperAdmin, err := currentUser.IsSuperAdmin()
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
		return
	}
	// Acting on one's own account is always allowed. Otherwise the caller
	// needs ModifySystem at minimum, and — unless they're a Super Admin —
	// the target user must belong to the caller's own organization.
	if currentUser.Id != id {
		if !hasSystem {
			JSONResponse(w, models.Response{Success: false, Message: http.StatusText(http.StatusForbidden)}, http.StatusForbidden)
			return
		}
		if !isSuperAdmin {
			target, err := models.GetUser(id)
			if err != nil {
				JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusNotFound)
				return
			}
			if target.OrganizationId != currentUser.OrganizationId {
				JSONResponse(w, models.Response{Success: false, Message: http.StatusText(http.StatusForbidden)}, http.StatusForbidden)
				return
			}
			// A Super Admin outranks an Org Admin even when both sit in
			// the same organization (the bootstrap account lives in the
			// default one), so it can't be read, edited, locked or deleted
			// from below.
			if target.Role.Slug == models.RoleSuperAdmin {
				JSONResponse(w, models.Response{Success: false, Message: http.StatusText(http.StatusForbidden)}, http.StatusForbidden)
				return
			}
		}
	}
	existingUser, err := models.GetUser(id)
	if err != nil {
		JSONResponse(w, models.Response{Success: false, Message: "User not found"}, http.StatusNotFound)
		return
	}
	switch {
	case r.Method == "GET":
		JSONResponse(w, forViewer(existingUser, currentUser), http.StatusOK)
	case r.Method == "DELETE":
		err = models.DeleteUser(id)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		log.Infof("Deleted user account for %s", existingUser.Username)
		JSONResponse(w, models.Response{Success: true, Message: "User deleted Successfully!"}, http.StatusOK)
	case r.Method == "PUT":
		ur := &userRequest{}
		err = json.NewDecoder(r.Body).Decode(ur)
		if err != nil {
			log.Errorf("error decoding user request: %v", err)
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		err = ur.Validate(&existingUser)
		if err != nil {
			log.Errorf("invalid user request received: %v", err)
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
			return
		}
		existingUser.Username = ur.Username
		// Only users with the ModifySystem permission are able to update a
		// user's role. This prevents a privilege escalation letting users
		// upgrade their own account.
		if !hasSystem && ur.Role != existingUser.Role.Slug {
			JSONResponse(w, models.Response{Success: false, Message: ErrInsufficientPermission.Error()}, http.StatusBadRequest)
			return
		}
		// The same goes for the lock and the forced password change: without
		// this, a user could clear either flag on their own record with
		// their API key. Ported from Gophish-NG, with one difference:
		// setting a new password is what the forced change asks for, so
		// that request may clear the flag.
		changesPasswordFlag := ur.PasswordChangeRequired != existingUser.PasswordChangeRequired
		if changesPasswordFlag && !ur.PasswordChangeRequired && ur.Password != "" {
			changesPasswordFlag = false
		}
		if !hasSystem && (ur.AccountLocked != existingUser.AccountLocked || changesPasswordFlag) {
			JSONResponse(w, models.Response{Success: false, Message: ErrInsufficientPermission.Error()}, http.StatusBadRequest)
			return
		}
		// Only a Super Admin may grant (or already hold) the Super Admin
		// role. Otherwise an Org Admin could promote a user straight past
		// every organization boundary this package enforces.
		if ur.Role == models.RoleSuperAdmin && !isSuperAdmin {
			JSONResponse(w, models.Response{Success: false, Message: ErrInsufficientPermission.Error()}, http.StatusBadRequest)
			return
		}
		role, err := models.GetRoleBySlug(ur.Role)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		// If our user is trying to change the role of an admin or super
		// admin, we need to ensure that it isn't the last user account with
		// that role.
		if existingUser.Role.Slug == models.RoleAdmin && existingUser.Role.ID != role.ID {
			err = models.EnsureEnoughAdmins()
			if err != nil {
				JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
				return
			}
		}
		if existingUser.Role.Slug == models.RoleSuperAdmin && existingUser.Role.ID != role.ID {
			err = models.EnsureEnoughSuperAdmins()
			if err != nil {
				JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
				return
			}
		}
		existingUser.Role = role
		existingUser.RoleID = role.ID
		// Only a Super Admin may move a user to a different organization.
		if isSuperAdmin && ur.OrganizationId != 0 && ur.OrganizationId != existingUser.OrganizationId {
			if _, err := models.GetOrganization(ur.OrganizationId); err != nil {
				JSONResponse(w, models.Response{Success: false, Message: "Organization not found"}, http.StatusBadRequest)
				return
			}
			existingUser.OrganizationId = ur.OrganizationId
		}
		// We don't force the password to be provided, since it may be an admin
		// managing the user's account, and making a simple change like
		// updating the username or role. However, if it _is_ provided, we'll
		// update the stored hash after validating the new password meets our
		// password policy.
		//
		// Note that we don't force the current password to be provided. The
		// assumption here is that the API key is a proper bearer token proving
		// authenticated access to the account.
		existingUser.PasswordChangeRequired = ur.PasswordChangeRequired
		if ur.Password != "" {
			err = auth.CheckPasswordPolicy(ur.Password)
			if err != nil {
				JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusBadRequest)
				return
			}
			hash, err := auth.GeneratePasswordHash(ur.Password)
			if err != nil {
				JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
				return
			}
			existingUser.Hash = hash
		}
		existingUser.AccountLocked = ur.AccountLocked
		err = models.PutUser(&existingUser)
		if err != nil {
			JSONResponse(w, models.Response{Success: false, Message: err.Error()}, http.StatusInternalServerError)
			return
		}
		JSONResponse(w, forViewer(existingUser, currentUser), http.StatusOK)
	}
}
