//-----------------------------------------------------------------------------
// Copyright (c) 2022-present Detlef Stern
//
// This file is part of zettelstore-client.
//
// Zettelstore client is licensed under the latest version of the EUPL
// (European Union Public License). Please see file LICENSE.txt for your rights
// and obligations under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2022-present Detlef Stern
//-----------------------------------------------------------------------------

package client_test

import (
	"context"
	"flag"
	"net/http"
	"net/url"
	"testing"

	"t73f.de/r/zsc/client"
	"t73f.de/r/zsc/domain/id"
	"t73f.de/r/zsc/domain/meta"
	"t73f.de/r/zsc/webapi"
)

func TestZettelList(t *testing.T) {
	c := getClient()
	if _, err := c.QueryZettel(context.Background(), ""); err != nil {
		t.Error(err)
	}
}

func TestGetProtectedZettel(t *testing.T) {
	c := getClient()
	if _, err := c.GetZettel(context.Background(), id.ZidStartupConfiguration, webapi.PartZettel); err != nil {
		if cErr, ok := err.(*client.Error); !ok || cErr.StatusCode != http.StatusForbidden {
			t.Error(err)
		}
	}
}

func TestEmptyGetReferences(t *testing.T) {
	c := getClient()
	urls, err := c.GetReferences(context.Background(), id.ZidLicense, webapi.PartZettel)
	if err != nil {
		t.Error(err)
	} else if len(urls) > 0 {
		t.Error(urls)
	}
}

func TestGetSzZettel(t *testing.T) {
	c := getClient()
	value, err := c.GetEvaluatedSz(context.Background(), id.ZidDefaultHome, webapi.PartContent)
	if err != nil {
		t.Error(err)
		return
	}
	if value.IsNil() {
		t.Error("No data")
	}
}

func TestIsReady(t *testing.T) {
	c := getClient()
	value, err := c.IsReady(context.Background())
	if err != nil {
		t.Error(err)
		return
	}
	_ = value
}

func TestSiteInfo(t *testing.T) {
	c := getClient()
	siteInfo, err := c.GetSiteInfo(context.Background())
	if err != nil {
		t.Error(err)
		return
	}
	_ = siteInfo
}

func TestMetadataInfo(t *testing.T) {
	c := getClient()
	metaInfo, err := c.GetMetadataInfo(context.Background())
	if err != nil {
		t.Error(err)
		return
	}
	if len(metaInfo) < 10 {
		t.Error("not enough meta-info:", metaInfo)
	}
	metaInfo, err = c.GetMetadataInfo(context.Background(), meta.KeyTitle)
	if err != nil {
		t.Error(err)
		return
	}
	if len(metaInfo) != 1 {
		t.Error("not just one meta-info:", metaInfo)
	}
	mi := metaInfo[0]
	if mi.Name != meta.KeyTitle ||
		mi.Type != meta.TypeEmpty.Name ||
		mi.IsSet || mi.IsManaged || mi.IsProperty {
		t.Error("wrong metaInfo:", mi)
	}
}

var baseURL string

func init() {
	flag.StringVar(&baseURL, "base-url", "http://localhost:23123/", "Base URL")
}

func getClient() *client.Client {
	u, err := url.Parse(baseURL)
	if err != nil {
		panic(err)
	}
	return client.NewClient(u)
}

func TestBase(t *testing.T) {
	exp := baseURL
	got := getClient().Base()
	if exp != got {
		t.Errorf("Base: expected=%q, but got=%q", exp, got)
	}
}

// TestMain controls whether client API tests should run or not.
func TestMain(m *testing.M) {
	flag.Parse()
	if baseURL != "" {
		m.Run()
	}
}
