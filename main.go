package main

import (
	"crypto/md5"
	"encoding/hex"
	"log"
	"math/rand"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	// Create Fiber app with custom error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Requested-With",
	}))

	// Health check endpoint
	app.Get("/health/", func(c *fiber.Ctx) error {
		return c.JSON(HealthResponse{Status: "ok"})
	})

	// User status endpoint
	app.Get("/:version/user_status/:userId", func(c *fiber.Ctx) error {
		version := c.Params("version")
		if version != "v1" {
			return c.Status(400).JSON(HTTPValidationError{
				Detail: []ValidationError{
					{
						Loc:  []interface{}{"path", "version"},
						Msg:  "Only version 'v1' is supported",
						Type: "value_error",
					},
				},
			})
		}

		userId := c.Params("userId")

		// Validate userId is not empty
		if userId == "" {
			return c.Status(400).JSON(HTTPValidationError{
				Detail: []ValidationError{
					{
						Loc:  []interface{}{"path", "userId"},
						Msg:  "userId is required",
						Type: "value_error",
					},
				},
			})
		}

		// Use the same deterministic logic as in personalization
		// to determine if user has history available
		hasHistory := classifyUserHistory(userId)

		return c.JSON(UserStatusResponse{
			HistoryAvailable: hasHistory,
		})
	})

	// Personalization endpoint with version support
	app.Post("/:version/personalize/", func(c *fiber.Ctx) error {
		version := c.Params("version")
		if version != "v1" {
			return c.Status(400).JSON(HTTPValidationError{
				Detail: []ValidationError{
					{
						Loc:  []interface{}{"path", "version"},
						Msg:  "Only version 'v1' is supported",
						Type: "value_error",
					},
				},
			})
		}

		var req PersonalizeRequestModel
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(HTTPValidationError{
				Detail: []ValidationError{
					{
						Loc:  []interface{}{"body"},
						Msg:  "Invalid JSON format",
						Type: "value_error",
					},
				},
			})
		}

		// Validate request
		if err := validateRequest(req); err != nil {
			return c.Status(422).JSON(err)
		}

		// Generate response
		response := generatePersonalizedResponse(req)
		return c.JSON(response)
	})

	// Start server
	log.Println("Starting server on port 2222...")
	log.Fatal(app.Listen(":2222"))
}

// validateRequest performs manual validation with detailed error reporting
func validateRequest(req PersonalizeRequestModel) *HTTPValidationError {
	var errors []ValidationError

	// Validate common fields
	if req.Common.UserID == "" {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "common", "userid"},
			Msg:  "userid is required",
			Type: "value_error",
		})
	}

	if req.Common.LocationID == "" {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "common", "locationid"},
			Msg:  "locationid is required",
			Type: "value_error",
		})
	}

	if req.Common.StartsOn == "" {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "common", "startson"},
			Msg:  "startson is required",
			Type: "value_error",
		})
	}

	if req.Common.EndsOn == "" {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "common", "endson"},
			Msg:  "endson is required",
			Type: "value_error",
		})
	}

	// Validate offers
	if len(req.Offers.ClusterID) == 0 {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "offers", "clusterid"},
			Msg:  "clusterid array cannot be empty",
			Type: "value_error",
		})
	}

	if len(req.Offers.Score) == 0 {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "offers", "score"},
			Msg:  "score array cannot be empty",
			Type: "value_error",
		})
	}

	// Validate array lengths match
	if len(req.Offers.ClusterID) != len(req.Offers.Score) {
		errors = append(errors, ValidationError{
			Loc:  []interface{}{"body", "offers"},
			Msg:  "clusterid and score arrays must have the same length",
			Type: "value_error",
		})
	}

	if len(errors) > 0 {
		return &HTTPValidationError{Detail: errors}
	}

	return nil
}

// generatePersonalizedResponse creates the personalized ranking response
func generatePersonalizedResponse(req PersonalizeRequestModel) PersonalizeResponseModel {
	clusterCount := len(req.Offers.ClusterID)

	// Create base ranking (1-indexed positions)
	baseRanking := make([]int, clusterCount)
	for i := 0; i < clusterCount; i++ {
		baseRanking[i] = i + 1
	}

	// Generate deterministic user classification
	userSeed := req.Common.UserID + req.Common.LocationID
	hasHistory := classifyUserHistory(userSeed)

	// Generate LTR ranking (shuffled based on scores and user)
	ltrRank := shuffleRanking(baseRanking, userSeed+"ltr")

	// Generate final ranking
	finalRank := shuffleRanking(baseRanking, userSeed+"final")

	response := PersonalizeResponseModel{
		FinalRank:        finalRank,
		LtrRank:          ltrRank,
		HistoryAvailable: hasHistory,
	}

	// Add conditional perso_rank if user has history
	if hasHistory {
		persoRank := shuffleRanking(baseRanking, userSeed+"perso")
		response.PersoRank = &persoRank
	}

	return response
}

// classifyUserHistory determines if a user has history based on deterministic logic
func classifyUserHistory(seed string) bool {
	return true
	//hash := simpleHash(seed)
	// ~60% of users have history
	//return hash%10 < 6
}

// shuffleRanking performs deterministic Fisher-Yates shuffle
func shuffleRanking(original []int, seed string) []int {
	result := make([]int, len(original))
	copy(result, original)

	hash := simpleHash(seed)
	rng := rand.New(rand.NewSource(int64(hash)))

	// Fisher-Yates shuffle
	for i := len(result) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		result[i], result[j] = result[j], result[i]
	}

	return result
}

// simpleHash creates a simple hash from a string for seeding
func simpleHash(s string) uint32 {
	hasher := md5.New()
	hasher.Write([]byte(s))
	hashBytes := hasher.Sum(nil)
	hashStr := hex.EncodeToString(hashBytes)

	// Take first 8 characters and convert to uint32
	hashInt, _ := strconv.ParseUint(hashStr[:8], 16, 32)
	return uint32(hashInt)
}
