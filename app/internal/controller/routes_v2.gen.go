// Code generated from api/openapi.yaml by go generate. DO NOT EDIT.

package controller

import "github.com/labstack/echo/v5"

const v2Prefix = "/api/v2"

type v2Operations struct {
	listCategories      echo.HandlerFunc
	listEvents          echo.HandlerFunc
	createEvent         echo.HandlerFunc
	getEvent            echo.HandlerFunc
	replaceEvent        echo.HandlerFunc
	deleteEvent         echo.HandlerFunc
	addEventCategories  echo.HandlerFunc
	createParticipation echo.HandlerFunc
	deleteParticipation echo.HandlerFunc
	listReviews         echo.HandlerFunc
	createReview        echo.HandlerFunc
	createImage         echo.HandlerFunc
	getImage            echo.HandlerFunc
	createToken         echo.HandlerFunc
	createUser          echo.HandlerFunc
	replaceCurrentUser  echo.HandlerFunc
	listCreatedEvents   echo.HandlerFunc
	listJoinedEvents    echo.HandlerFunc
	getUser             echo.HandlerFunc
}

func registerV2(e *echo.Echo, handlers v2Operations, auth echo.MiddlewareFunc, requests *v2Requests) {
	group := e.Group(v2Prefix)
	group.Add("GET", "/categories", handlers.listCategories)
	group.Add("GET", "/event", handlers.listEvents)
	group.Add("POST", "/event", handlers.createEvent, auth, requests.validate("application/json", "#/components/schemas/EventCreate", 422, 400))
	group.Add("GET", "/event/:id", handlers.getEvent, validateV2ID)
	group.Add("PUT", "/event/:id", handlers.replaceEvent, auth, validateV2ID, requests.validate("application/json", "#/components/schemas/EventReplace", 422, 400))
	group.Add("DELETE", "/event/:id", handlers.deleteEvent, auth, validateV2ID)
	group.Add("POST", "/event/:id/categories", handlers.addEventCategories, auth, validateV2ID, requests.validate("application/json", "#/components/schemas/EventCategories", 422, 400))
	group.Add("POST", "/event/:id/participants", handlers.createParticipation, auth, validateV2ID)
	group.Add("DELETE", "/event/:id/participants", handlers.deleteParticipation, auth, validateV2ID)
	group.Add("GET", "/event/:id/reviews", handlers.listReviews, validateV2ID)
	group.Add("POST", "/event/:id/reviews", handlers.createReview, auth, validateV2ID, requests.validate("application/json", "#/components/schemas/ReviewCreate", 422, 400))
	group.Add("POST", "/image", handlers.createImage, auth, requests.validate("multipart/form-data", "#/components/schemas/ImageUpload", 422, 400))
	group.Add("GET", "/image/:id", handlers.getImage, validateV2ID)
	group.Add("POST", "/token", handlers.createToken, requests.validate("application/json", "#/components/schemas/Credentials", 422, 400))
	group.Add("POST", "/user", handlers.createUser, requests.validate("application/json", "#/components/schemas/UserCreate", 422, 400))
	group.Add("PUT", "/user/me", handlers.replaceCurrentUser, auth, requests.validate("application/json", "#/components/schemas/UserReplace", 422, 400))
	group.Add("GET", "/user/me/event", handlers.listCreatedEvents, auth)
	group.Add("GET", "/user/me/participations", handlers.listJoinedEvents, auth)
	group.Add("GET", "/user/:id", handlers.getUser, auth, validateV2ID)
}
