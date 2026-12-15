// SPDX-FileCopyrightText: 2022 Great Software Laboratory Pvt. Ltd
// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
//
// SPDX-License-Identifier: Apache-2.0

package factory

import "testing"

func TestInitConfigFactoryLoadsGlobalRanID(t *testing.T) {
	if err := InitConfigFactory("../config/gnbsim.yaml"); err != nil {
		t.Fatalf("InitConfigFactory returned error: %v", err)
	}

	gnb, ok := AppConfig.Configuration.Gnbs["gnb1"]
	if !ok {
		t.Fatal("expected gnb1 to be present in configuration")
	}

	plmn := gnb.RanId.GetPlmnId()
	if plmn.GetMcc() != "208" || plmn.GetMnc() != "93" {
		t.Fatalf("unexpected PLMN in globalRanId: %+v", plmn)
	}

	if !gnb.RanId.HasGNbId() {
		t.Fatal("expected globalRanId.gNbId to be populated")
	}

	gnbID := gnb.RanId.GetGNbId()
	if gnbID.GetBitLength() != 24 || gnbID.GetGNBValue() != "001001" {
		t.Fatalf("unexpected gNbId in globalRanId: %+v", gnbID)
	}
}
