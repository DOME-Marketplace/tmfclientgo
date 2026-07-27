package api

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// ValidationResult represents the result of validating a single object
type ValidationResult struct {
	ObjectID      string              `json:"object_id"`
	Href          string              `json:"href"`
	ObjectType    string              `json:"object_type"`
	Valid         bool                `json:"-"`
	Errors        []ValidationError   `json:"errors,omitempty"`
	Warnings      []ValidationWarning `json:"-"`
	ErrorsFixed   []ValidationError   `json:"-"`
	WarningsFixed []ValidationWarning `json:"-"`
	Timestamp     time.Time           `json:"-"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

func (vr *ValidationResult) String() string {
	var buf strings.Builder
	buf.WriteString("ValidationError{")
	buf.WriteString("ObjectID=")
	buf.WriteString(vr.ObjectID)

	out, _ := json.Marshal(vr.Errors)

	buf.WriteString(string(out))
	buf.WriteString("}")
	return buf.String()
}

// The names of some special objects in the DOME ecosystem
const ProductOffering = "productOffering"
const ProductSpecification = "productSpecification"
const ProductOfferingPrice = "productOfferingPrice"
const ServiceSpecification = "serviceSpecification"
const ResourceSpecification = "resourceSpecification"
const Category = "category"
const Catalog = "catalog"
const Organization = "organization"
const Individual = "individual"

var withoutRelyingParty = []string{Category, Organization, Individual}

func IsWithoutRelyingParty(resourceName string) bool {
	return slices.Contains(withoutRelyingParty, strings.ToLower(resourceName))
}

var RequiredFieldsForAllObjects = []string{
	"id", "href",
}

var RecommendedFieldsForAllObjects = []string{
	"name", "version", "lastUpdate",
}

var DoNotRequireRelatedParties = []string{
	"category",
	"individual",
	"organization",
}

var DoNotRequireBuyerInfo = []string{
	"category",
	"individual",
	"organization",
	"catalog",
	"productoffering",
	"productspecification",
	"productofferingprice",
	"resourcespecification",
	"servicespecification",
}
