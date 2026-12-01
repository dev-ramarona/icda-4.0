package handlerUser

import (
	modelUser "backend/main/user/models"
	handlerPublic "backend/public/handlers"
	modelPublic "backend/public/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Pipeline match + sort sederhana
func simplePipeline(find bson.M, sort bson.D) mongo.Pipeline {
	pipeline := mongo.Pipeline{{{Key: "$match", Value: find}}}
	if len(sort) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$sort", Value: sort}})
	}
	return pipeline
}

// Ambil daftar `key` saja dari sebuah koleksi user_*
func getKeys(collection string, find bson.M) ([]string, error) {
	pipeline := append(simplePipeline(find, bson.D{{Key: "key", Value: 1}}),
		bson.D{{Key: "$project", Value: bson.D{{Key: "key", Value: 1}, {Key: "_id", Value: 0}}}})
	keys := []string{}
	rows, err := handlerPublic.GetPagedata[struct {
		Key string `bson:"key"`
	}](collection, pipeline, 0, 0)
	if err != nil {
		return keys, err
	}
	for _, row := range rows.Data {
		keys = append(keys, row.Key)
	}
	return keys, nil
}

// Get Account
func GetAccounts(find bson.M, sort bson.D, page, limit int) (modelPublic.PublicPagedata[modelUser.UserAccounts], error) {
	return handlerPublic.GetPagedata[modelUser.UserAccounts]("user_account", simplePipeline(find, sort), page, limit)
}

// Get menus
func GetMenus(find bson.M, sort bson.D, page, limit int) (modelPublic.PublicPagedata[modelUser.UserMenus], error) {
	return handlerPublic.GetPagedata[modelUser.UserMenus]("user_menu", simplePipeline(find, sort), page, limit)
}

// Get role
func GetRoles(find bson.M, sort bson.D, page, limit int) (modelPublic.PublicPagedata[modelUser.UserRoles], error) {
	return handlerPublic.GetPagedata[modelUser.UserRoles]("user_role", simplePipeline(find, sort), page, limit)
}

// Get key roles
func GetKeyRoles(find bson.M) ([]string, error) { return getKeys("user_role", find) }

// Get Formats
func GetFormats(find bson.M, sort bson.D, page, limit int) (modelPublic.PublicPagedata[modelUser.UserFormats], error) {
	return handlerPublic.GetPagedata[modelUser.UserFormats]("user_format", simplePipeline(find, sort), page, limit)
}

// Get key formats
func GetKeyFormats(find bson.M) ([]string, error) { return getKeys("user_format", find) }

// Get permits
func GetPermits(find bson.M, sort bson.D, page, limit int) (modelPublic.PublicPagedata[modelUser.UserPermits], error) {
	return handlerPublic.GetPagedata[modelUser.UserPermits]("user_permit", simplePipeline(find, sort), page, limit)
}

// Get key permits
func GetKeyPermits(find bson.M) ([]string, error) { return getKeys("user_permit", find) }
