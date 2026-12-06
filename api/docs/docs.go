package docs

import "github.com/swaggo/swag"

const docTemplate = `{
    "schemes": {{ marshal .Schemes }},
    "swagger": "2.0",
    "info": {
        "description": "{{escape .Description}}",
        "title": "{{.Title}}",
        "contact": {},
        "version": "{{.Version}}"
    },
    "host": "{{.Host}}",
    "basePath": "{{.BasePath}}",
    "paths": {
        "/api/v1/analyses/{id}": {
            "get": {
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "analyses"
                ],
                "summary": "Get analysis",
                "parameters": [
                    {
                        "type": "integer",
                        "description": "Analysis ID",
                        "name": "id",
                        "in": "path",
                        "required": true
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.Analysis"
                        }
                    },
                    "404": {
                        "description": "Not Found",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.ErrorResponse"
                        }
                    }
                }
            }
        },
        "/api/v1/analyses/{id}/result": {
            "get": {
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "analyses"
                ],
                "summary": "Get analysis result via gRPC",
                "parameters": [
                    {
                        "type": "integer",
                        "description": "Analysis ID",
                        "name": "id",
                        "in": "path",
                        "required": true
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    },
                    "404": {
                        "description": "Not Found",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.ErrorResponse"
                        }
                    }
                }
            }
        },
        "/api/v1/patients": {
            "post": {
                "consumes": [
                    "application/json"
                ],
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "patients"
                ],
                "summary": "Create patient",
                "parameters": [
                    {
                        "description": "Patient data",
                        "name": "patient",
                        "in": "body",
                        "required": true,
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.PatientCreateRequest"
                        }
                    }
                ],
                "responses": {
                    "201": {
                        "description": "Created",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.Patient"
                        }
                    },
                    "400": {
                        "description": "Bad Request",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.ErrorResponse"
                        }
                    }
                }
            }
        },
        "/api/v1/patients/{id}": {
            "get": {
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "patients"
                ],
                "summary": "Get patient",
                "parameters": [
                    {
                        "type": "integer",
                        "description": "Patient ID",
                        "name": "id",
                        "in": "path",
                        "required": true
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.Patient"
                        }
                    },
                    "404": {
                        "description": "Not Found",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.ErrorResponse"
                        }
                    }
                }
            }
        },
        "/api/v1/patients/{id}/analyses": {
            "get": {
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "patients"
                ],
                "summary": "Get patient analyses",
                "parameters": [
                    {
                        "type": "integer",
                        "description": "Patient ID",
                        "name": "id",
                        "in": "path",
                        "required": true
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "type": "array",
                            "items": {
                                "$ref": "#/definitions/med_analyses_services_data-service_internal_models.Analysis"
                            }
                        }
                    },
                    "404": {
                        "description": "Not Found",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.ErrorResponse"
                        }
                    }
                }
            },
            "post": {
                "consumes": [
                    "application/json"
                ],
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "analyses"
                ],
                "summary": "Create analysis",
                "parameters": [
                    {
                        "type": "integer",
                        "description": "Patient ID",
                        "name": "id",
                        "in": "path",
                        "required": true
                    },
                    {
                        "description": "Analysis indicators",
                        "name": "analysis",
                        "in": "body",
                        "required": true,
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.AnalysisCreateRequest"
                        }
                    }
                ],
                "responses": {
                    "201": {
                        "description": "Created",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.Analysis"
                        }
                    },
                    "400": {
                        "description": "Bad Request",
                        "schema": {
                            "$ref": "#/definitions/med_analyses_services_data-service_internal_models.ErrorResponse"
                        }
                    }
                }
            }
        }
    },
    "definitions": {
        "med_analyses_services_data-service_internal_models.Analysis": {
            "type": "object",
            "properties": {
                "created_at": {
                    "type": "string"
                },
                "hct": {
                    "type": "number"
                },
                "hgb": {
                    "type": "number"
                },
                "id": {
                    "type": "integer"
                },
                "lymph": {
                    "type": "number"
                },
                "mcv": {
                    "type": "number"
                },
                "neut": {
                    "type": "number"
                },
                "patient_id": {
                    "type": "integer"
                },
                "plt": {
                    "type": "number"
                },
                "processed_at": {
                    "type": "string"
                },
                "rbc": {
                    "type": "number"
                },
                "status": {
                    "type": "string"
                },
                "wbc": {
                    "type": "number"
                }
            }
        },
        "med_analyses_services_data-service_internal_models.AnalysisCreateRequest": {
            "type": "object",
            "required": [
                "hct",
                "hgb",
                "lymph",
                "mcv",
                "neut",
                "plt",
                "rbc",
                "wbc"
            ],
            "properties": {
                "hct": {
                    "type": "number"
                },
                "hgb": {
                    "type": "number"
                },
                "lymph": {
                    "type": "number"
                },
                "mcv": {
                    "type": "number"
                },
                "neut": {
                    "type": "number"
                },
                "plt": {
                    "type": "number"
                },
                "rbc": {
                    "type": "number"
                },
                "wbc": {
                    "type": "number"
                }
            }
        },
        "med_analyses_services_data-service_internal_models.ErrorResponse": {
            "type": "object",
            "properties": {
                "error": {
                    "type": "string"
                }
            }
        },
        "med_analyses_services_data-service_internal_models.Patient": {
            "type": "object",
            "properties": {
                "birth_date": {
                    "type": "string"
                },
                "created_at": {
                    "type": "string"
                },
                "full_name": {
                    "type": "string"
                },
                "gender": {
                    "type": "string"
                },
                "id": {
                    "type": "integer"
                }
            }
        },
        "med_analyses_services_data-service_internal_models.PatientCreateRequest": {
            "type": "object",
            "required": [
                "birth_date",
                "full_name",
                "gender"
            ],
            "properties": {
                "birth_date": {
                    "type": "string"
                },
                "full_name": {
                    "type": "string"
                },
                "gender": {
                    "type": "string",
                    "enum": [
                        "MALE",
                        "FEMALE"
                    ]
                }
            }
        }
    }
}`

// SwaggerInfo holds exported Swagger Info so clients can modify it
var SwaggerInfo = &swag.Spec{
	Version:          "",
	Host:             "",
	BasePath:         "",
	Schemes:          []string{},
	Title:            "",
	Description:      "",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
	LeftDelim:        "{{",
	RightDelim:       "}}",
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
