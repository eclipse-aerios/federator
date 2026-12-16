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

package models

type ApiHealth struct {
	Status               string           `json:"status,omitempty"`
	OrionLdStatus        string           `json:"orionLdStatus,omitempty"`
	Domain               string           `json:"domain,omitempty"`
	DomainStatus         string           `json:"domainStatus"`
	PeerFederatorDomain  string           `json:"peerFederatorDomain"`
	PeerFederatorStatus  string           `json:"peerFederatorStatus"`
	IsEntrypoint         bool             `json:"isEntrypoint,omitempty"`
	Message              string           `json:"message"`
	DetailedErrorMessage string           `json:"detailedErrorMessage,omitempty"`
	FederatedDomains     FederatedDomains `json:"federatedDomains,omitempty"`
}

type FederatedDomains struct {
	Total int    `json:"total,omitempty"`
	Names string `json:"names,omitempty"`
}
