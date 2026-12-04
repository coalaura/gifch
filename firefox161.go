package main

import (
	"crypto/rand"

	"github.com/bogdanfinn/fhttp/http2"
	"github.com/bogdanfinn/tls-client/profiles"
	tls "github.com/bogdanfinn/utls"
	"github.com/bogdanfinn/utls/dicttls"
)

func Firefox161Profile() profiles.ClientProfile {
	return profiles.NewClientProfile(
		tls.ClientHelloID{
			Client:      "Firefox",
			Version:     "161",
			SpecFactory: clientHello,
		},
		map[http2.SettingID]uint32{
			http2.SettingHeaderTableSize:   65536,
			http2.SettingEnablePush:        0,
			http2.SettingInitialWindowSize: 131072,
			http2.SettingMaxFrameSize:      16384,
		},
		[]http2.SettingID{
			http2.SettingHeaderTableSize,
			http2.SettingEnablePush,
			http2.SettingInitialWindowSize,
			http2.SettingMaxFrameSize,
		},
		[]string{":method", ":path", ":authority", ":scheme"},
		12517377, // Initial connection WINDOW_UPDATE increment.
		nil,      // No standalone PRIORITY frames.
		&http2.PriorityParam{
			Weight: 41, // Encoded weight 41 means weight 42.
		},
		3,     // First request stream in the captures.
		false, // HTTPS.
		map[uint64]uint64{
			1:         65536,
			7:         20,
			727725890: 0,
			16765559:  1,
			51:        1,
			8:         1,
		},
		[]uint64{1, 7, 727725890, 16765559, 51, 8},
		0, // No HTTP/3 priority parameter.
		[]string{":method", ":scheme", ":authority", ":path"},
		true, // Send a GREASE frame on the HTTP/3 control stream.
	)
}

func clientHello() (tls.ClientHelloSpec, error) {
	// NSS fills the GREASE ECH enc field with 32 pseudorandom bytes.
	enc := make([]byte, 32)

	_, err := rand.Read(enc)
	if err != nil {
		return tls.ClientHelloSpec{}, err
	}

	return tls.ClientHelloSpec{
		TLSVersMin: tls.VersionTLS12,
		TLSVersMax: tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
			tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
			tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_RSA_WITH_AES_128_CBC_SHA,
			tls.TLS_RSA_WITH_AES_256_CBC_SHA,
		},
		CompressionMethods: []byte{tls.CompressionNone},
		Extensions: []tls.TLSExtension{
			&tls.SNIExtension{},
			&tls.ExtendedMasterSecretExtension{},
			&tls.RenegotiationInfoExtension{Renegotiation: tls.RenegotiateOnceAsClient},
			&tls.SupportedCurvesExtension{Curves: []tls.CurveID{
				tls.X25519MLKEM768, tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521,
			}},
			&tls.SupportedPointsExtension{SupportedPoints: []byte{tls.PointFormatUncompressed}},
			&tls.SessionTicketExtension{},
			&tls.ALPNExtension{AlpnProtocols: []string{"h2", "http/1.1"}},
			&tls.StatusRequestExtension{},
			&tls.DelegatedCredentialsExtension{SupportedSignatureAlgorithms: []tls.SignatureScheme{
				tls.ECDSAWithP256AndSHA256, tls.ECDSAWithP384AndSHA384,
				tls.ECDSAWithP521AndSHA512, tls.ECDSAWithSHA1,
			}},
			&tls.SCTExtension{},
			// Firefox reuses the X25519 public key within this ClientHello.
			&tls.KeyShareExtension{KeyShares: append(
				tls.ReuseHybridAndClassicalKeyShares(
					tls.KeyShare{Group: tls.X25519MLKEM768},
					tls.KeyShare{Group: tls.X25519},
				),
				tls.KeyShare{Group: tls.CurveP256},
			)},
			&tls.SupportedVersionsExtension{Versions: []uint16{tls.VersionTLS13, tls.VersionTLS12}},
			&tls.SignatureAlgorithmsExtension{SupportedSignatureAlgorithms: []tls.SignatureScheme{
				tls.ECDSAWithP256AndSHA256, tls.ECDSAWithP384AndSHA384, tls.ECDSAWithP521AndSHA512,
				tls.PSSWithSHA256, tls.PSSWithSHA384, tls.PSSWithSHA512,
				tls.PKCS1WithSHA256, tls.PKCS1WithSHA384, tls.PKCS1WithSHA512,
				tls.ECDSAWithSHA1, tls.PKCS1WithSHA1,
			}},
			&tls.PSKKeyExchangeModesExtension{Modes: []uint8{tls.PskModeDHE}},
			&tls.FakeRecordSizeLimitExtension{Limit: 16385},
			&tls.UtlsCompressCertExtension{Algorithms: []tls.CertCompressionAlgo{
				tls.CertCompressionZlib, tls.CertCompressionBrotli, tls.CertCompressionZstd,
			}},
			&tls.GREASEEncryptedClientHelloExtension{
				CandidateCipherSuites: []tls.HPKESymmetricCipherSuite{
					{KdfId: dicttls.HKDF_SHA256, AeadId: dicttls.AEAD_AES_128_GCM},
					{KdfId: dicttls.HKDF_SHA256, AeadId: dicttls.AEAD_CHACHA20_POLY1305},
				},
				EncapsulatedKey: enc,
				// For the captured ClientHello and SNI, NSS padded the inner
				// to 224 bytes. uTLS adds the 16-byte AEAD tag on the wire.
				CandidatePayloadLens: []uint16{224},
			},
		},
	}, nil
}
