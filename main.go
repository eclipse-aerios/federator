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

package main

import (
	"crypto/tls"
	"log"
	"net/http"

	"github.com/eclipse-aerios/federator/config"
	"github.com/eclipse-aerios/federator/router"
	"github.com/eclipse-aerios/federator/utils"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("aeriOS Federator")
	log.Println("Developed in Go, REST API using GinGonic framework")

	// Load environment variables
	config.LoadEnvVars()
	if !config.TLS_CERTIFICATE_VALIDATION {
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	initialization := &utils.Initialization{}
	err := initialization.InitializeFederator()

	if err != nil {
		log.Println(err)
		log.Fatalln("Couldn't initialize the aeriOS Federator in this domain")
	}
	log.Println("aeriOS Federator successfully initialized")
	log.Println("=============================================================")

	app := router.NewRouter()
	app.Run(":" + config.APP_PORT)
}
