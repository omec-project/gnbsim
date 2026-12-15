// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
//
// SPDX-License-Identifier: Apache-2.0

package ngap

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"

	gnbctx "github.com/omec-project/gnbsim/gnodeb/context"
	"github.com/omec-project/gnbsim/ngapconv"
	"github.com/omec-project/gnbsim/util/ngapTestpacket"
	"github.com/omec-project/ngap/v2"
	"github.com/omec-project/ngap/v2/aper"
	"github.com/omec-project/ngap/v2/ngapType"
)

func GetNGSetupRequest(gnb *gnbctx.GNodeB) ([]byte, error) {
	gnb.Log.Debugf("building NG Setup Request for gNB %s with %d supported TAs", gnb.GnbName, len(gnb.SupportedTaList))

	message := ngapTestpacket.BuildNGSetupRequest()

	// GlobalRANNodeID
	ie := message.InitiatingMessage.Value.NGSetup.ProtocolIEs.List[0]
	*ie.Value.GlobalRANNodeID = ngapconv.RanIDToNgap(gnb.RanId)

	// RANNodeName
	ie = message.InitiatingMessage.Value.NGSetup.ProtocolIEs.List[1]
	ie.Value.RANNodeName.Value = gnb.GnbName

	// TAC
	ie = message.InitiatingMessage.Value.NGSetup.ProtocolIEs.List[2]

	supportedTaList := ie.Value.SupportedTAList
	// Clearing default entries.
	supportedTaList.List = nil

	for _, ta := range gnb.SupportedTaList {
		tac, err := hex.DecodeString(ta.Tac)
		if err != nil {
			gnb.Log.Errorln("DecodeString returned:", err)
			return nil, fmt.Errorf("invalid TAC")
		}
		supportedTaItem := ngapType.SupportedTAItem{}
		supportedTaItem.TAC.Value = tac

		broadcastPLMNList := &supportedTaItem.BroadcastPLMNList
		for _, plmnItem := range ta.BroadcastPLMNList {
			// BroadcastPLMNItem in BroadcastPLMNList
			broadcastPLMNItem := ngapType.BroadcastPLMNItem{}
			broadcastPLMNItem.PLMNIdentity = ngapconv.PlmnIdToNgap(plmnItem.PlmnId)

			sliceSupportList := &broadcastPLMNItem.TAISliceSupportList
			for _, snssai := range plmnItem.TaiSliceSupportList {
				// SliceSupportItem in SliceSupportList
				sliceSupportItem := ngapType.SliceSupportItem{}
				sliceSupportItem.SNSSAI = ngapconv.SNssaiToNgap(snssai)
				sliceSupportList.List = append(sliceSupportList.List, sliceSupportItem)
			}
			broadcastPLMNList.List = append(broadcastPLMNList.List, broadcastPLMNItem)
		}
		supportedTaList.List = append(supportedTaList.List, supportedTaItem)
	}

	encodedMessage, err := ngap.Encoder(message)
	if err != nil {
		gnb.Log.Errorln("NG Setup Request encoding failed:", err)
		return nil, err
	}

	gnb.Log.Debugf("built NG Setup Request for gNB %s (%d bytes)", gnb.GnbName, len(encodedMessage))

	return encodedMessage, nil
}

// GetInitialUEMessage encodes NGAP InitialUEMessage for the given UE.
//
//	gnbue: gNB-UE context.
//	nasPdu: value of id-NAS-PDU from the UE.
func GetInitialUEMessage(gnbue *gnbctx.GnbCpUe, nasPdu []byte, tmsi string) ([]byte, error) {
	message := ngapTestpacket.BuildInitialUEMessage(gnbue.GnbUeNgapId, nasPdu, tmsi)
	ies := message.InitiatingMessage.Value.InitialUEMessage.ProtocolIEs.List

	if e := updateUserLocationInformation(gnbue.Gnb, ies[2].Value.UserLocationInformation); e != nil {
		return nil, e
	}

	return ngap.Encoder(message)
}

// GetUplinkNASTransport encodes NGAP UplinkNASTransport for the given UE.
//
//	gnbue: gNB-UE context.
//	nasPdu: value of id-NAS-PDU from the UE.
func GetUplinkNASTransport(gnbue *gnbctx.GnbCpUe, nasPdu []byte) ([]byte, error) {
	message := ngapTestpacket.BuildUplinkNasTransport(gnbue.AmfUeNgapId, gnbue.GnbUeNgapId, nasPdu)
	ies := message.InitiatingMessage.Value.UplinkNASTransport.ProtocolIEs.List

	if e := updateUserLocationInformation(gnbue.Gnb, ies[3].Value.UserLocationInformation); e != nil {
		return nil, e
	}

	return ngap.Encoder(message)
}

func GetUEContextReleaseRequest(gnbue *gnbctx.GnbCpUe) ([]byte, error) {
	var pduSessIds []int64
	f := func(k any, v any) bool {
		pduSessIds = append(pduSessIds, k.(int64))
		return true
	}

	gnbue.GnbUpUes.Range(f)

	message := ngapTestpacket.BuildUEContextReleaseRequest(gnbue.AmfUeNgapId,
		gnbue.GnbUeNgapId, pduSessIds)

	lst := message.InitiatingMessage.Value.UEContextReleaseRequest.ProtocolIEs.List

	// Cause
	ie := lst[len(lst)-1]
	ie.Value.Cause.RadioNetwork.Value = ngapType.CauseRadioNetworkPresentUserInactivity

	return ngap.Encoder(message)
}

// GetUplinkNASTransport encodes NGAP UEContextReleaseComplete for the given UE.
//
//	gnbue: gNB-UE context.
//	nasPdu: value of id-NAS-PDU from the UE.
func GetUEContextReleaseComplete(gnbue *gnbctx.GnbCpUe) ([]byte, error) {
	var pduSessIds []int64
	gnbue.GnbUpUes.Range(func(k any, v any) bool {
		pduSessIds = append(pduSessIds, k.(int64))
		return true
	})

	message := ngapTestpacket.BuildUEContextReleaseComplete(gnbue.AmfUeNgapId, gnbue.GnbUeNgapId, pduSessIds)
	ies := message.SuccessfulOutcome.Value.UEContextRelease.ProtocolIEs.List

	if e := updateUserLocationInformation(gnbue.Gnb, ies[2].Value.UserLocationInformation); e != nil {
		return nil, e
	}

	return ngap.Encoder(message)
}

// updateUserLocationInformation updates UserLocationInformation element to match gNB information.
//
//	gnb: gNB context.
//	uli: UserLocationInformation prepared by ngapTestpacket package.
func updateUserLocationInformation(gnb *gnbctx.GNodeB, uli *ngapType.UserLocationInformation) error {
	nr := uli.UserLocationInformationNR

	nr.NRCGI.PLMNIdentity = ngapconv.PlmnIdToNgap(gnb.RanId.GetPlmnId())
	nr.TAI.PLMNIdentity = nr.NRCGI.PLMNIdentity

	gnbId := gnb.RanId.GetGNbId()
	if gnbId.GetGNBValue() == "" || gnbId.GetBitLength() == 0 {
		return errors.New("missing GNB ID")
	}
	if gnbId.GetBitLength() > 36 {
		return fmt.Errorf("invalid GNB ID bit length: %d", gnbId.GetBitLength())
	}

	gnbID, e := strconv.ParseUint(gnbId.GetGNBValue(), 16, 64)
	if e != nil {
		return fmt.Errorf("invalid GNB ID: %w", e)
	}
	if gnbID >= (uint64(1) << uint64(gnbId.GetBitLength())) {
		return fmt.Errorf("GNB ID 0x%s exceeds bit length %d", gnbId.GetGNBValue(), gnbId.GetBitLength())
	}
	// NRCI contains gnbID and cellID, here we assume cellID is zero
	nrci := gnbID << uint64(36-gnbId.GetBitLength())
	nrciBuf := [8]byte{}
	binary.BigEndian.PutUint64(nrciBuf[:], nrci)
	nr.NRCGI.NRCellIdentity.Value.Bytes = nrciBuf[3:]

	if len(gnb.SupportedTaList) < 1 {
		return errors.New("unexpected empty SupportedTaList")
	}
	tac, e := hex.DecodeString(gnb.SupportedTaList[0].Tac)
	if e != nil {
		return fmt.Errorf("invalid TAC: %w", e)
	}
	nr.TAI.TAC.Value = aper.OctetString(tac)

	return nil
}

// GetHandoverRequired builds and encodes a HandoverRequired NGAP message for the source gNB.
// targetGnb is the target gNodeB context; pduSessionIds are the active PDU sessions to hand over.
func GetHandoverRequired(gnbue *gnbctx.GnbCpUe, targetGnb *gnbctx.GNodeB, sourceToTargetContainer []byte) ([]byte, error) {
	targetRanId := ngapconv.RanIDToNgap(targetGnb.RanId)

	if len(targetGnb.SupportedTaList) == 0 {
		return nil, errors.New("target gNB has no supported TAs")
	}
	tac, err := hex.DecodeString(targetGnb.SupportedTaList[0].Tac)
	if err != nil {
		return nil, fmt.Errorf("invalid target TAC: %w", err)
	}
	if len(targetGnb.SupportedTaList[0].BroadcastPLMNList) == 0 {
		return nil, errors.New("target gNB supported TA has no broadcast PLMN entries")
	}
	targetTai := ngapType.TAI{}
	targetTai.PLMNIdentity = ngapconv.PlmnIdToNgap(targetGnb.SupportedTaList[0].BroadcastPLMNList[0].PlmnId)
	targetTai.TAC.Value = aper.OctetString(tac)

	var pduSessionIds []int64
	gnbue.GnbUpUes.Range(func(k, v any) bool {
		pduSessionIds = append(pduSessionIds, k.(int64))
		return true
	})

	message := ngapTestpacket.BuildHandoverRequired(
		gnbue.AmfUeNgapId, gnbue.GnbUeNgapId,
		targetRanId, targetTai, pduSessionIds, sourceToTargetContainer,
	)
	return ngap.Encoder(message)
}

// GetHandoverRequestAcknowledge builds and encodes a HandoverRequestAcknowledge NGAP message.
// The target gNB sends this after successfully preparing handover resources.
func GetHandoverRequestAcknowledge(gnbue *gnbctx.GnbCpUe, pduSessions []*ngapTestpacket.PduSession, n3Ip string) ([]byte, error) {
	message := ngapTestpacket.BuildHandoverRequestAcknowledge(
		gnbue.AmfUeNgapId, gnbue.GnbUeNgapId, pduSessions, n3Ip,
	)
	return ngap.Encoder(message)
}

// GetHandoverNotify builds and encodes a HandoverNotify NGAP message.
// The target gNB sends this to notify the AMF that the UE has arrived.
func GetHandoverNotify(gnbue *gnbctx.GnbCpUe) ([]byte, error) {
	gnb := gnbue.Gnb

	gnbId := gnb.RanId.GetGNbId()
	if gnbId.GetGNBValue() == "" || gnbId.GetBitLength() == 0 {
		return nil, errors.New("missing GNB ID for HandoverNotify")
	}
	if gnbId.GetBitLength() > 36 {
		return nil, fmt.Errorf("invalid GNB ID bit length: %d", gnbId.GetBitLength())
	}
	gnbIDVal, e := strconv.ParseUint(gnbId.GetGNBValue(), 16, 64)
	if e != nil {
		return nil, fmt.Errorf("invalid GNB ID: %w", e)
	}
	if gnbIDVal >= (uint64(1) << uint64(gnbId.GetBitLength())) {
		return nil, fmt.Errorf("GNB ID 0x%s exceeds bit length %d", gnbId.GetGNBValue(), gnbId.GetBitLength())
	}
	nrci := gnbIDVal << uint64(36-gnbId.GetBitLength())
	nrciBuf := [8]byte{}
	binary.BigEndian.PutUint64(nrciBuf[:], nrci)

	plmnId := ngapconv.PlmnIdToNgap(gnb.RanId.GetPlmnId())

	nrCellIdentity := aper.BitString{
		Bytes:     nrciBuf[3:],
		BitLength: 36,
	}

	if len(gnb.SupportedTaList) == 0 {
		return nil, errors.New("target gNB has no supported TAs for HandoverNotify")
	}
	tac, err := hex.DecodeString(gnb.SupportedTaList[0].Tac)
	if err != nil {
		return nil, fmt.Errorf("invalid TAC: %w", err)
	}

	message := ngapTestpacket.BuildHandoverNotify(
		gnbue.AmfUeNgapId, gnbue.GnbUeNgapId,
		plmnId, nrCellIdentity, aper.OctetString(tac),
	)
	return ngap.Encoder(message)
}
