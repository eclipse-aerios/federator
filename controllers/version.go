// Copyright (c) 2024 Contributors to the Eclipse Foundation
//
// See the NOTICE file(s) distributed with this work for additional
// information regarding copyright ownership.
//
// This program and the accompanying materials are made available under
// the terms of the Apache License, Version 2.0, which is available at
// https://www.apache.org/licenses/LICENSE-2.0
//
// SPDX-License-Identifier: Apache-2.0

package controllers

import (
	"net/http"

	"github.com/eclipse-aerios/federator/config"
	"github.com/eclipse-aerios/federator/models"
	"github.com/gin-gonic/gin"
)

var buildTime string
var commitHash string

type VersionController struct {
}

func (v *VersionController) Version(c *gin.Context) {
	apiVersion := models.ApiVersion{
		Version:     config.API_VERSION,
		BuildTime:   buildTime,
		CommitHash:  commitHash,
		ServiceName: config.SERVICE_NAME,
	}
	c.JSON(http.StatusOK, apiVersion)
}
