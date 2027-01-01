package reports_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/bidirekt/cli/internal/paint"
	"github.com/bidirekt/cli/internal/reports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decodeCheck(t *testing.T, answer string) reports.CheckReport {
	t.Helper()

	var check reports.CheckReport
	require.NoError(t, json.Unmarshal([]byte(answer), &check))

	return check
}

func TestFormatNotDeployableReportPrintsEachBreakingCounterpartByNameAndIgnoresTheKeysItDoesNotShow(t *testing.T) {
	check := decodeCheck(t, `{
  "message": "contract checked successfully",
  "participant": "checkout",
  "version": "1.5",
  "environment": "production",
  "deployable": false,
  "verdict": [{ "name": "checkout" }, { "plain": " 1.5 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "pet-store": {
      "deployable": false,
      "participantVersion": "2.0",
      "header": [{ "name": "pet-store" }, { "plain": " (2.0, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "GET", "path": "/pets" },
          "title": [{ "code": "GET /pets" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [{ "name": "checkout" }, { "plain": " calls " }, { "code": "GET /pets" }, { "plain": ", but " }, { "name": "pet-store" }, { "plain": " doesn't provide it" }],
                  "causes": [],
                  "fixes": [{ "participant": "checkout", "beingDeployed": true, "action": "stop calling it" }, { "participant": "pet-store", "beingDeployed": false, "action": "publish it" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": []
    },
    "payments": {
      "deployable": false,
      "participantVersion": "3.1",
      "header": [{ "name": "payments" }, { "plain": " (3.1, deployed)" }],
      "resources": [],
      "fields": [
        {
          "field": [{ "code": "\"$.amount\"" }],
          "text": [{ "name": "checkout" }, { "plain": " reads it as " }, { "code": "number" }, { "plain": ", but " }, { "name": "payments" }, { "plain": " provides " }, { "code": "string" }],
          "fixes": [{ "participant": "checkout", "beingDeployed": true, "action": "read it as string" }, { "participant": "payments", "beingDeployed": false, "action": "provide it as number" }],
          "places": [
            {
              "at": [{ "code": "POST /charges" }, { "plain": " response 201 at " }, { "code": "\"$.amount\"" }],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer", "details": { "property": "$.amount", "consumerPropertyType": "number", "providerPropertyType": "string" } }]
            }
          ],
          "graph": null
        }
      ]
    },
    "catalog": {
      "deployable": false,
      "members": { "inventory": "4.0", "reviews": "1.1" },
      "header": [{ "name": "catalog" }, { "plain": " (inventory 4.0 + reviews 1.1, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "graphql", "operation": "query", "field": "product" },
          "title": [{ "code": "query product" }],
          "lines": [
            {
              "text": [{ "name": "checkout" }, { "plain": " calls " }, { "code": "query product" }, { "plain": ", but " }, { "name": "catalog" }, { "plain": " can't be built in " }, { "name": "production" }],
              "causes": [[{ "plain": "inventory 4.0 resolves Product.price as Float, but reviews 1.1 as String" }]],
              "fixes": [{ "participant": "catalog subgraphs", "beingDeployed": false, "action": "make it compose" }],
              "graph": "catalog",
              "breaks": [{ "reason": "provider_graph_not_composable", "role": "consumer", "details": { "graph": "catalog", "cause": "…", "causes": "…" } }]
            }
          ],
          "interactions": []
        }
      ],
      "fields": []
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `checkout 1.5 cannot be deployed to production

catalog (inventory 4.0 + reviews 1.1, deployed):
  query product
    - checkout calls query product, but catalog can't be built in production
      inventory 4.0 resolves Product.price as Float, but reviews 1.1 as String
      → catalog subgraphs: make it compose
      deployed graph: /graphs/catalog

payments (3.1, deployed):
  "$.amount" — checkout reads it as number, but payments provides string
    → checkout: read it as string
    → payments: provide it as number
      · POST /charges response 201 at "$.amount"

pet-store (2.0, deployed):
  GET /pets
    response 200:
      - checkout calls GET /pets, but pet-store doesn't provide it
        → checkout: stop calling it
        → pet-store: publish it
`, report)
}

func TestFormatNotDeployableReportLeavesTheCompatibleCounterpartsOut(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 2.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_api": {
      "deployable": false,
      "participantVersion": "4.0.0",
      "header": [{ "name": "petstore_api" }, { "plain": " (4.0.0, deployed)" }],
      "resources": [],
      "fields": [
        {
          "field": [{ "code": "NewPet.name" }],
          "text": [{ "name": "petstore_web" }, { "plain": " sends it only sometimes, but " }, { "name": "petstore_api" }, { "plain": " requires it" }],
          "fixes": [
            { "participant": "petstore_web", "beingDeployed": true, "action": "always send it" },
            { "participant": "petstore_api", "beingDeployed": false, "action": "handle its absence in the code, then mark it optional there" }
          ],
          "places": [
            {
              "at": [
                { "code": "POST /pets" },
                { "plain": " request at " },
                { "code": "\"$.name\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "NewPetRecord.name" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_optional_in_consumer_required_in_provider", "role": "consumer" }]
            }
          ],
          "graph": null
        },
        {
          "field": [{ "code": "NewPetRecord.ownerId" }],
          "text": [{ "name": "petstore_web" }, { "plain": " doesn't send it, but " }, { "name": "petstore_api" }, { "plain": " requires it" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "send it" }, { "participant": "petstore_api", "beingDeployed": false, "action": "stop requiring it, then mark it optional there" }],
          "places": [
            {
              "at": [
                { "code": "POST /pets" },
                { "plain": " request at " },
                { "code": "\"$.ownerId\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "NewPetRecord.ownerId" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_missing_in_consumer", "role": "consumer" }]
            }
          ],
          "graph": null
        },
        {
          "field": [{ "code": "Pet.photoUrl" }],
          "text": [{ "name": "petstore_web" }, { "plain": " reads it, but " }, { "name": "petstore_api" }, { "plain": " doesn't provide it" }],
          "fixes": [
            { "participant": "petstore_web", "beingDeployed": true, "action": "stop reading it, or handle its absence in the code and mark it optional" },
            { "participant": "petstore_api", "beingDeployed": false, "action": "provide it" }
          ],
          "places": [{ "at": [{ "code": "GET /pets/*" }, { "plain": " response 200 at " }, { "code": "\"$.photoUrl\"" }], "breaks": [{ "reason": "property_missing_in_provider", "role": "consumer" }] }],
          "graph": null
        },
        {
          "field": [{ "code": "Pet.weight" }],
          "text": [{ "name": "petstore_web" }, { "plain": " reads it as " }, { "code": "integer" }, { "plain": ", but " }, { "name": "petstore_api" }, { "plain": " provides " }, { "code": "float" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "read it as float" }, { "participant": "petstore_api", "beingDeployed": false, "action": "provide it as integer there" }],
          "places": [
            {
              "at": [
                { "code": "GET /pets/*" },
                { "plain": " response 200 at " },
                { "code": "\"$.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            }
          ],
          "graph": null
        }
      ]
    },
    "petstore_payments": { "deployable": true, "participantVersion": "1.4.0", "header": [{ "name": "petstore_payments" }, { "plain": " (1.4.0, deployed)" }], "resources": [], "fields": [] },
    "petstore_reviews": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "petstore_reviews" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "GET", "path": "/reviews/*" },
          "title": [{ "code": "GET /reviews/*" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [{ "name": "petstore_web" }, { "plain": " calls " }, { "code": "GET /reviews/*" }, { "plain": ", but " }, { "name": "petstore_reviews" }, { "plain": " doesn't provide it" }],
                  "causes": [],
                  "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "stop calling it" }, { "participant": "petstore_reviews", "beingDeployed": false, "action": "publish it" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": []
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 2.0.0 cannot be deployed to production

petstore_api (4.0.0, deployed):
  NewPet.name — petstore_web sends it only sometimes, but petstore_api requires it
    → petstore_web: always send it
    → petstore_api: handle its absence in the code, then mark it optional there
      · POST /pets request at "$.name" (petstore_api: NewPetRecord.name)
  NewPetRecord.ownerId — petstore_web doesn't send it, but petstore_api requires it
    → petstore_web: send it
    → petstore_api: stop requiring it, then mark it optional there
      · POST /pets request at "$.ownerId" (petstore_api: NewPetRecord.ownerId)
  Pet.photoUrl — petstore_web reads it, but petstore_api doesn't provide it
    → petstore_web: stop reading it, or handle its absence in the code and mark it optional
    → petstore_api: provide it
      · GET /pets/* response 200 at "$.photoUrl"
  Pet.weight — petstore_web reads it as integer, but petstore_api provides float
    → petstore_web: read it as float
    → petstore_api: provide it as integer there
      · GET /pets/* response 200 at "$.weight" (petstore_api: PetRecord.weight)

petstore_reviews:
  GET /reviews/*
    response 200:
      - petstore_web calls GET /reviews/*, but petstore_reviews doesn't provide it
        → petstore_web: stop calling it
        → petstore_reviews: publish it
`, report)
}

func TestFormatNotDeployableReportPrintsTheBreaksOfAWholeResourceBeforeItsInteractions(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_api" }, { "plain": " 3.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_web": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "petstore_web" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "POST", "path": "/pets" },
          "title": [{ "code": "POST /pets" }],
          "lines": [
            {
              "text": [{ "name": "petstore_api" }, { "plain": " removed " }, { "code": "POST /pets" }, { "plain": ", but " }, { "name": "petstore_web" }, { "plain": " still calls it" }],
              "causes": [],
              "fixes": [
                { "participant": "petstore_api", "beingDeployed": true, "action": "keep it until petstore_web stops calling it" },
                { "participant": "petstore_web", "beingDeployed": false, "action": "stop calling it" }
              ],
              "graph": null,
              "breaks": [{ "reason": "provider_resource_removed_but_still_consumed", "role": "provider" }]
            }
          ],
          "interactions": []
        },
        {
          "resource": { "protocol": "rest", "method": "DELETE", "path": "/pets/*" },
          "title": [{ "code": "DELETE /pets/*" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [
                    { "name": "petstore_api" },
                    { "plain": " now answers " },
                    { "code": "DELETE /pets/*" },
                    { "plain": " only with 204, but " },
                    { "name": "petstore_web" },
                    { "plain": " still reads response 200" }
                  ],
                  "causes": [],
                  "fixes": [
                    { "participant": "petstore_api", "beingDeployed": true, "action": "keep answering 200 until petstore_web stops reading it" },
                    { "participant": "petstore_web", "beingDeployed": false, "action": "read response 204" }
                  ],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_interaction_removed_but_still_consumed", "role": "provider" }]
                }
              ]
            },
            {
              "interaction": "response 202",
              "lines": [
                {
                  "text": [
                    { "name": "petstore_api" },
                    { "plain": " now answers " },
                    { "code": "DELETE /pets/*" },
                    { "plain": " only with 204, but " },
                    { "name": "petstore_web" },
                    { "plain": " still reads response 202" }
                  ],
                  "causes": [],
                  "fixes": [
                    { "participant": "petstore_api", "beingDeployed": true, "action": "keep answering 202 until petstore_web stops reading it" },
                    { "participant": "petstore_web", "beingDeployed": false, "action": "read response 204" }
                  ],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_interaction_removed_but_still_consumed", "role": "provider" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": []
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_api 3.0.0 cannot be deployed to production

petstore_web:
  POST /pets
    - petstore_api removed POST /pets, but petstore_web still calls it
      → petstore_api: keep it until petstore_web stops calling it
      → petstore_web: stop calling it
  DELETE /pets/*
    response 200:
      - petstore_api now answers DELETE /pets/* only with 204, but petstore_web still reads response 200
        → petstore_api: keep answering 200 until petstore_web stops reading it
        → petstore_web: read response 204
    response 202:
      - petstore_api now answers DELETE /pets/* only with 204, but petstore_web still reads response 202
        → petstore_api: keep answering 202 until petstore_web stops reading it
        → petstore_web: read response 204
`, report)
}

func TestFormatNotDeployableReportCountsThePlacesOfAFieldOnlyWhenThereAreMany(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 2.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_api": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "petstore_api" }],
      "resources": [],
      "fields": [
        {
          "field": [{ "code": "Pet.weight" }],
          "text": [{ "name": "petstore_web" }, { "plain": " reads it as " }, { "code": "integer" }, { "plain": ", but " }, { "name": "petstore_api" }, { "plain": " provides " }, { "code": "float" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "read it as float" }, { "participant": "petstore_api", "beingDeployed": false, "action": "provide it as integer there" }],
          "places": [
            {
              "at": [
                { "code": "GET /pets" },
                { "plain": " response 200 at " },
                { "code": "\"$[].weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetSummary.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            },
            {
              "at": [
                { "code": "POST /pets" },
                { "plain": " response 200 at " },
                { "code": "\"$.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            },
            {
              "at": [
                { "code": "POST /pets" },
                { "plain": " response 201 at " },
                { "code": "\"$.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            },
            {
              "at": [
                { "code": "GET /pets/*" },
                { "plain": " response 200 at " },
                { "code": "\"$.mother.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            },
            {
              "at": [
                { "code": "GET /pets/*" },
                { "plain": " response 200 at " },
                { "code": "\"$.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            },
            {
              "at": [
                { "code": "PUT /pets/*" },
                { "plain": " response 200 at " },
                { "code": "\"$.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            }
          ],
          "graph": null
        }
      ]
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 2.0.0 cannot be deployed to production

petstore_api:
  Pet.weight — petstore_web reads it as integer, but petstore_api provides float (6 places)
    → petstore_web: read it as float
    → petstore_api: provide it as integer there
      · GET /pets response 200 at "$[].weight" (petstore_api: PetSummary.weight)
      · POST /pets response 200 at "$.weight" (petstore_api: PetRecord.weight)
      · POST /pets response 201 at "$.weight" (petstore_api: PetRecord.weight)
      · GET /pets/* response 200 at "$.mother.weight" (petstore_api: PetRecord.weight)
      · GET /pets/* response 200 at "$.weight" (petstore_api: PetRecord.weight)
      · PUT /pets/* response 200 at "$.weight" (petstore_api: PetRecord.weight)
`, report)
}

func TestFormatNotDeployableReportPrintsTheResourcesBeforeTheFields(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 2.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_api": {
      "deployable": false,
      "participantVersion": "4.0.0",
      "header": [{ "name": "petstore_api" }, { "plain": " (4.0.0, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "POST", "path": "/pets/*/archive" },
          "title": [{ "code": "POST /pets/*/archive" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [{ "name": "petstore_web" }, { "plain": " reads response 200, but " }, { "name": "petstore_api" }, { "plain": " answers only 204" }],
                  "causes": [],
                  "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "read response 204" }, { "participant": "petstore_api", "beingDeployed": false, "action": "answer 200" }],
                  "graph": null,
                  "breaks": [{ "reason": "provider_resource_interaction_not_found", "role": "consumer" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": [
        {
          "field": [{ "code": "\"$.owner.uuid\"" }],
          "text": [{ "name": "petstore_web" }, { "plain": " doesn't accept null, but " }, { "name": "petstore_api" }, { "plain": " may provide null" }],
          "fixes": [
            { "participant": "petstore_web", "beingDeployed": true, "action": "handle null in the code, then mark it nullable" },
            { "participant": "petstore_api", "beingDeployed": false, "action": "stop providing null" }
          ],
          "places": [
            {
              "at": [{ "code": "GET /pets/*" }, { "plain": " response 200 at " }, { "code": "\"$.owner.uuid\"" }],
              "breaks": [{ "reason": "property_nullable_in_provider_not_nullable_in_consumer", "role": "consumer" }]
            }
          ],
          "graph": null
        },
        {
          "field": [{ "code": "Pet.weight" }],
          "text": [{ "name": "petstore_web" }, { "plain": " reads it as " }, { "code": "integer" }, { "plain": ", but " }, { "name": "petstore_api" }, { "plain": " provides " }, { "code": "float" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "read it as float" }, { "participant": "petstore_api", "beingDeployed": false, "action": "provide it as integer there" }],
          "places": [
            {
              "at": [
                { "code": "GET /pets" },
                { "plain": " response 200 at " },
                { "code": "\"$[].weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetSummary.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            },
            {
              "at": [
                { "code": "GET /pets/*" },
                { "plain": " response 200 at " },
                { "code": "\"$.weight\"" },
                { "plain": " (" },
                { "name": "petstore_api" },
                { "plain": ": " },
                { "code": "PetRecord.weight" },
                { "plain": ")" }
              ],
              "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }]
            }
          ],
          "graph": null
        }
      ]
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 2.0.0 cannot be deployed to production

petstore_api (4.0.0, deployed):
  POST /pets/*/archive
    response 200:
      - petstore_web reads response 200, but petstore_api answers only 204
        → petstore_web: read response 204
        → petstore_api: answer 200
  "$.owner.uuid" — petstore_web doesn't accept null, but petstore_api may provide null
    → petstore_web: handle null in the code, then mark it nullable
    → petstore_api: stop providing null
      · GET /pets/* response 200 at "$.owner.uuid"
  Pet.weight — petstore_web reads it as integer, but petstore_api provides float (2 places)
    → petstore_web: read it as float
    → petstore_api: provide it as integer there
      · GET /pets response 200 at "$[].weight" (petstore_api: PetSummary.weight)
      · GET /pets/* response 200 at "$.weight" (petstore_api: PetRecord.weight)
`, report)
}

func TestFormatNotDeployableReportPrintsTheGraphLinkUnderAFieldsPlaces(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 3.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_graph": {
      "deployable": false,
      "members": { "petstore_api": "1.4.0", "petstore_reviews": "2.0.0" },
      "header": [{ "name": "petstore_graph" }, { "plain": " (petstore_api 1.4.0 + petstore_reviews 2.0.0, deployed)" }],
      "resources": [],
      "fields": [
        {
          "field": [{ "code": "Pet.name" }],
          "text": [{ "name": "petstore_web" }, { "plain": " reads it, but " }, { "name": "petstore_graph" }, { "plain": " doesn't provide it" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "stop reading it" }, { "participant": "petstore_graph", "beingDeployed": false, "action": "provide it" }],
          "places": [{ "at": [{ "code": "query reviews" }, { "plain": " returns at " }, { "code": "\"$[].pet.name\"" }], "breaks": [{ "reason": "property_missing_in_provider", "role": "consumer" }] }],
          "graph": "petstore_graph"
        }
      ]
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 3.0.0 cannot be deployed to production

petstore_graph (petstore_api 1.4.0 + petstore_reviews 2.0.0, deployed):
  Pet.name — petstore_web reads it, but petstore_graph doesn't provide it
    → petstore_web: stop reading it
    → petstore_graph: provide it
      · query reviews returns at "$[].pet.name"
    deployed graph: /graphs/petstore_graph
`, report)
}

func TestFormatNotDeployableReportPrintsEachCauseOfAGraphThatDoesNotCompose(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 3.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_api": {
      "deployable": false,
      "participantVersion": "1.4.0",
      "header": [{ "name": "petstore_api" }, { "plain": " (1.4.0, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "graphql", "operation": "query", "field": "pets" },
          "title": [{ "code": "query pets" }],
          "lines": [
            {
              "text": [{ "name": "petstore_web" }, { "plain": " calls " }, { "code": "query pets" }, { "plain": ", but " }, { "name": "petstore_api" }, { "plain": " doesn't provide it" }],
              "causes": [],
              "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "stop calling it" }, { "participant": "petstore_api", "beingDeployed": false, "action": "publish it" }],
              "graph": null,
              "breaks": [{ "reason": "provider_resource_not_found", "role": "consumer" }]
            }
          ],
          "interactions": []
        }
      ],
      "fields": [
        {
          "field": [{ "code": "Query.pet(owner:)" }],
          "text": [{ "name": "petstore_web" }, { "plain": " sends it, but " }, { "name": "petstore_api" }, { "plain": " doesn't accept it" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "stop sending it" }, { "participant": "petstore_api", "beingDeployed": false, "action": "accept it" }],
          "places": [{ "at": [{ "code": "query pet" }, { "plain": " arguments (argument " }, { "code": "\"owner\"" }, { "plain": ")" }], "breaks": [{ "reason": "property_missing_in_provider", "role": "consumer" }] }],
          "graph": null
        },
        {
          "field": [{ "code": "ReviewsArgs.first" }],
          "text": [{ "name": "petstore_web" }, { "plain": " sends it, but " }, { "name": "petstore_api" }, { "plain": " doesn't accept it" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "stop sending it" }, { "participant": "petstore_api", "beingDeployed": false, "action": "accept it" }],
          "places": [
            {
              "at": [{ "code": "query pet" }, { "plain": " returns at " }, { "code": "\"$.reviews\"" }, { "plain": " (argument " }, { "code": "\"first\"" }, { "plain": ")" }],
              "breaks": [{ "reason": "property_missing_in_provider", "role": "consumer" }]
            }
          ],
          "graph": null
        }
      ]
    },
    "petstore_graph": {
      "deployable": false,
      "members": { "petstore_api": "1.4.0", "petstore_orders": "1.0.0", "petstore_reviews": "2.0.0" },
      "header": [{ "name": "petstore_graph" }, { "plain": " (petstore_api 1.4.0 + petstore_orders 1.0.0 + petstore_reviews 2.0.0, deployed)" }],
      "resources": [
        {
          "resource": { "protocol": "graphql", "operation": "query", "field": "pet" },
          "title": [{ "code": "query pet" }],
          "lines": [
            {
              "text": [{ "name": "petstore_web" }, { "plain": " calls " }, { "code": "query pet" }, { "plain": ", but " }, { "name": "petstore_graph" }, { "plain": " can't be built in " }, { "name": "production" }],
              "causes": [
                [{ "plain": "petstore_api 1.4.0 and petstore_orders 1.0.0 both resolve Money.amount without @shareable" }],
                [{ "plain": "petstore_api 1.4.0 and petstore_orders 1.0.0 both resolve Money.currency without @shareable" }]
              ],
              "fixes": [{ "participant": "petstore_graph subgraphs", "beingDeployed": false, "action": "make it compose" }],
              "graph": "petstore_graph",
              "breaks": [{ "reason": "provider_graph_not_composable", "role": "consumer" }]
            }
          ],
          "interactions": []
        }
      ],
      "fields": []
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 3.0.0 cannot be deployed to production

petstore_api (1.4.0, deployed):
  query pets
    - petstore_web calls query pets, but petstore_api doesn't provide it
      → petstore_web: stop calling it
      → petstore_api: publish it
  Query.pet(owner:) — petstore_web sends it, but petstore_api doesn't accept it
    → petstore_web: stop sending it
    → petstore_api: accept it
      · query pet arguments (argument "owner")
  ReviewsArgs.first — petstore_web sends it, but petstore_api doesn't accept it
    → petstore_web: stop sending it
    → petstore_api: accept it
      · query pet returns at "$.reviews" (argument "first")

petstore_graph (petstore_api 1.4.0 + petstore_orders 1.0.0 + petstore_reviews 2.0.0, deployed):
  query pet
    - petstore_web calls query pet, but petstore_graph can't be built in production
      petstore_api 1.4.0 and petstore_orders 1.0.0 both resolve Money.amount without @shareable
      petstore_api 1.4.0 and petstore_orders 1.0.0 both resolve Money.currency without @shareable
      → petstore_graph subgraphs: make it compose
      deployed graph: /graphs/petstore_graph
`, report)
}

func TestFormatNotDeployableReportPrintsALineWithoutFixes(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 2.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_api": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "petstore_api" }],
      "resources": [
        {
          "resource": { "protocol": "rest", "method": "GET", "path": "/pets/*" },
          "title": [{ "code": "GET /pets/*" }],
          "lines": [],
          "interactions": [
            {
              "interaction": "response 200",
              "lines": [
                {
                  "text": [
                    { "plain": "some_future_reason (consumerField: Pet.photoUrl, consumerName: " },
                    { "name": "petstore_web" },
                    { "plain": ", property: $.photoUrl, providerName: " },
                    { "name": "petstore_api" },
                    { "plain": ")" }
                  ],
                  "causes": [],
                  "fixes": [],
                  "graph": null,
                  "breaks": [{ "reason": "some_future_reason", "role": "consumer" }]
                }
              ]
            }
          ]
        }
      ],
      "fields": []
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 2.0.0 cannot be deployed to production

petstore_api:
  GET /pets/*
    response 200:
      - some_future_reason (consumerField: Pet.photoUrl, consumerName: petstore_web, property: $.photoUrl, providerName: petstore_api)
`, report)
}

func TestFormatNotDeployableReportPrintsAQuotedPathAsSent(t *testing.T) {
	check := decodeCheck(t, `{
  "deployable": false,
  "verdict": [{ "name": "petstore_web" }, { "plain": " 2.0.0 cannot be deployed to " }, { "name": "production" }],
  "compared": [],
  "results": {
    "petstore_api": {
      "deployable": false,
      "participantVersion": null,
      "header": [{ "name": "petstore_api" }],
      "resources": [],
      "fields": [
        {
          "field": [{ "code": "\"$.owner[\"first.name\"]\"" }],
          "text": [{ "name": "petstore_web" }, { "plain": " reads it as " }, { "code": "integer" }, { "plain": ", but " }, { "name": "petstore_api" }, { "plain": " provides " }, { "code": "string" }],
          "fixes": [{ "participant": "petstore_web", "beingDeployed": true, "action": "read it as string" }, { "participant": "petstore_api", "beingDeployed": false, "action": "provide it as integer" }],
          "places": [{ "at": [{ "code": "GET /pets/*" }, { "plain": " response 200 at " }, { "code": "\"$.owner[\"first.name\"]\"" }], "breaks": [{ "reason": "property_type_mismatch", "role": "consumer" }] }],
          "graph": null
        }
      ]
    }
  }
}`)

	report := reports.FormatNotDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 2.0.0 cannot be deployed to production

petstore_api:
  "$.owner["first.name"]" — petstore_web reads it as integer, but petstore_api provides string
    → petstore_web: read it as string
    → petstore_api: provide it as integer
      · GET /pets/* response 200 at "$.owner["first.name"]"
`, report)
}

func TestFormatDeployableReportNamesTheCounterpartsComparedWith(t *testing.T) {
	check := decodeCheck(t, `{"deployable": true, "verdict": [{"name": "petstore_web"}, {"plain": " 3.0.0 can be deployed to "}, {"name": "production"}], "compared": [{"plain": "compared with: "}, {"name": "petstore_admin"}, {"plain": ", "}, {"name": "petstore_api"}], "results": {}}`)

	report := reports.FormatDeployableReport(paint.For(&bytes.Buffer{}), check)

	assert.Equal(t, `petstore_web 3.0.0 can be deployed to production
compared with: petstore_admin, petstore_api
`, report)
}

func TestReportsPaintOnlyTheVerdict(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	brush := paint.For(&bytes.Buffer{})

	deployable := reports.FormatDeployableReport(brush, reports.CheckReport{
		Deployable: true,
		Verdict:    reports.Phrase{{Name: "petstore_web"}, {Plain: " 3.0.0 can be deployed to "}, {Name: "production"}},
		Compared:   reports.Phrase{{Plain: "compared with: "}, {Name: "petstore_api"}},
	})
	notDeployable := reports.FormatNotDeployableReport(brush, reports.CheckReport{
		Verdict: reports.Phrase{{Name: "petstore_web"}, {Plain: " 2.0.0 cannot be deployed to "}, {Name: "production"}},
		Results: map[string]reports.CounterpartReport{"petstore_reviews": {Header: reports.Phrase{{Name: "petstore_reviews"}}}},
	})

	assert.Equal(t, "\x1b[32mpetstore_web 3.0.0 can be deployed to production\x1b[0m\ncompared with: petstore_api\n", deployable)
	assert.Equal(t, "\x1b[31mpetstore_web 2.0.0 cannot be deployed to production\x1b[0m\n\npetstore_reviews:\n", notDeployable)
}
