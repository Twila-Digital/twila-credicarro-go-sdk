package credicarro_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	credicarro "github.com/Twila-Digital/twila-credicarro-go-sdk"
)

const intermediationProposalJSON = `{
 "id_proposta":"bea8d060-f93d-48eb-b6c4-45f64483cdd9","numero":1235,"id_simulacao":"123e4567-e89b-12d3-a456-426614174000",
 "enum_status":2,"status":"APROVADA","tipo":"Financing","data_criacao":"2026-10-12T14:05:08-03:00",
 "comprador":{"cpf":"12345678909","enum_biometria":0,"biometria":"NAO_INICIADA",
   "status_ativo":{"enum_etapa":6,"etapa":"ENVIO_DOCUMENTOS","enum_situacao":1,"situacao":"AGUARDANDO_ENVIO","enum_responsavel_acao":2,"responsavel_acao":"INTEGRADOR"},
   "etapas_concluidas":[],"documentos":[{"enum_tipo":5,"tipo":"COMPROVANTE_RESIDENCIA","enum_status":5,"status":"PENDENTE"}]},
 "vendedor":{"enum_biometria":0,"biometria":"NAO_INICIADA",
   "status_ativo":{"enum_etapa":14,"etapa":"DADOS_EMPRESA","enum_situacao":1,"situacao":"AGUARDANDO_ENVIO","enum_responsavel_acao":2,"responsavel_acao":"INTEGRADOR"},
   "etapas_concluidas":[{"enum_etapa":13,"etapa":"ACEITE_VENDEDOR","data":"2026-10-12T15:10:00-03:00"}],
   "documentos":[{"enum_tipo":11,"tipo":"CARTAO_CNPJ","enum_status":1,"status":"VALIDO"}],
   "tipo_pessoa":"JURIDICA","cnpj":"11222333000181","decisao":"ACEITO","data_decisao":"2026-10-12T15:10:00-03:00",
   "empresa":{"razao_social":"Loja Exemplo LTDA","nome_fantasia":"Loja Exemplo","cnpj":"11222333000181","data_abertura":"2020-01-01"}},
 "loja":{"cnpj":"99888777000166",
   "status_ativo":{"enum_etapa":11,"etapa":"PAGAMENTO","enum_situacao":3,"situacao":"EM_PROCESSAMENTO","enum_responsavel_acao":3,"responsavel_acao":"CREDICARRO"},
   "etapas_concluidas":[],"documentos":[]},
 "intermediacao":true
}`

func TestRequestSellerNotification(t *testing.T) {
	client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) })

	err := client.Proposals.RequestSellerNotification(context.Background(), testUUID, credicarro.SellerNotificationRequest{
		PersonType: credicarro.SellerPersonTypeIndividual, Email: "vendedor@exemplo.com", PhoneNumber: "+55 (11) 99999-9999",
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	req := api.recorded()[0]
	expected := map[string]interface{}{"tipo_pessoa": "FISICA", "email": "vendedor@exemplo.com", "celular": "+55 (11) 99999-9999"}
	if req.Method != http.MethodPost || req.Path != "v2/proposal/"+testUUID+"/seller/notification" || !reflect.DeepEqual(req.JSON(t), expected) {
		t.Fatalf("requisição incorreta: %s %s %v", req.Method, req.Path, req.JSON(t))
	}
	if req.Header.Get("Idempotency-Key") != "" {
		t.Fatal("a rota não usa Idempotency-Key")
	}
}

func TestSendSeller(t *testing.T) {
	t.Run("pessoa física", func(t *testing.T) {
		client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusCreated) })

		err := client.Proposals.SendSeller(context.Background(), testUUID, credicarro.Seller{
			PersonType: credicarro.SellerPersonTypeIndividual, Name: "Maria da Silva", Cpf: "98765432100",
			Email: "vendedor@exemplo.com", PhoneNumber: "+55 (11) 99999-9999",
		})
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		req := api.recorded()[0]
		expected := map[string]interface{}{
			"tipo_pessoa": "FISICA", "nome": "Maria da Silva", "cpf": "98765432100",
			"email": "vendedor@exemplo.com", "celular": "+55 (11) 99999-9999",
		}
		if req.Path != "v2/proposal/"+testUUID+"/seller" || !reflect.DeepEqual(req.JSON(t), expected) {
			t.Fatalf("requisição incorreta: %s %v", req.Path, req.JSON(t))
		}
	})

	t.Run("lojista envia cnpj no lugar de cpf", func(t *testing.T) {
		client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusCreated) })

		err := client.Proposals.SendSeller(context.Background(), testUUID, credicarro.Seller{
			PersonType: credicarro.SellerPersonTypeCompany, Name: "Loja Exemplo LTDA", Cnpj: "11222333000181",
			Email: "contato@exemplo.com", PhoneNumber: "+55 (11) 99999-9999",
		})
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		body := api.recorded()[0].JSON(t)
		if _, ok := body["cpf"]; ok || body["cnpj"] != "11222333000181" || body["tipo_pessoa"] != "JURIDICA" {
			t.Fatalf("corpo incorreto: %v", body)
		}
	})
}

func TestSendSellerDecision(t *testing.T) {
	for _, decision := range []credicarro.SellerDecision{credicarro.SellerDecisionAccepted, credicarro.SellerDecisionRefused} {
		client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
		if err := client.Proposals.SendSellerDecision(context.Background(), testUUID, decision); err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		req := api.recorded()[0]
		if req.Path != "v2/proposal/"+testUUID+"/seller/decision" || !reflect.DeepEqual(req.JSON(t), map[string]interface{}{"decisao": string(decision)}) {
			t.Fatalf("requisição incorreta: %s %v", req.Path, req.JSON(t))
		}
	}
}

func TestSendSellerDepositAccount(t *testing.T) {
	client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })

	err := client.Proposals.SendSellerDepositAccount(context.Background(), testUUID, credicarro.SellerDepositAccount{
		HolderDocument: "11222333000181", BankCode: "001", Branch: "1234", BranchDigit: "5", AccountNumber: "123456", AccountDigit: "X",
		AccountType: credicarro.DepositAccountTypeChecking,
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	req := api.recorded()[0]
	expected := map[string]interface{}{
		"documentoTitular": "11222333000181", "codigoBanco": "001", "agencia": "1234", "digitoAgencia": "5",
		"conta": "123456", "digitoConta": "X", "tipoConta": "CORRENTE",
	}
	if req.Path != "v2/proposal/"+testUUID+"/seller/deposit-account" || !reflect.DeepEqual(req.JSON(t), expected) {
		t.Fatalf("requisição incorreta: %s %v", req.Path, req.JSON(t))
	}
}

func TestSendSellerCompany(t *testing.T) {
	client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })

	err := client.Proposals.SendSellerCompany(context.Background(), testUUID, credicarro.SellerCompany{
		LegalName: "Loja Exemplo LTDA", TradeName: "Loja Exemplo", Cnpj: "11222333000181",
		Email: "contato@exemplo.com", PhoneNumber: "+55 (11) 99999-9999", OpeningDate: "2020-01-01",
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	req := api.recorded()[0]
	expected := map[string]interface{}{
		"razao_social": "Loja Exemplo LTDA", "nome_fantasia": "Loja Exemplo", "cnpj": "11222333000181",
		"email": "contato@exemplo.com", "telefone": "+55 (11) 99999-9999", "data_abertura": "2020-01-01",
	}
	if req.Path != "v2/proposal/"+testUUID+"/seller/company" || !reflect.DeepEqual(req.JSON(t), expected) {
		t.Fatalf("requisição incorreta: %s %v", req.Path, req.JSON(t))
	}
}

func TestSellerRoutesValidateBeforeSending(t *testing.T) {
	ctx := context.Background()
	individual := credicarro.Seller{PersonType: credicarro.SellerPersonTypeIndividual, Name: "Maria", Email: "v@exemplo.com", PhoneNumber: "+55 (11) 99999-9999"}
	company := credicarro.Seller{PersonType: credicarro.SellerPersonTypeCompany, Name: "Loja", Cpf: "98765432100"}

	cases := map[string]func(c *credicarro.Client) error{
		"notificação com id inválido": func(c *credicarro.Client) error {
			return c.Proposals.RequestSellerNotification(ctx, "../v1/customer", credicarro.SellerNotificationRequest{PersonType: credicarro.SellerPersonTypeIndividual})
		},
		"notificação sem tipo de pessoa": func(c *credicarro.Client) error {
			return c.Proposals.RequestSellerNotification(ctx, testUUID, credicarro.SellerNotificationRequest{Email: "v@exemplo.com"})
		},
		"vendedor com tipo de pessoa inválido": func(c *credicarro.Client) error {
			return c.Proposals.SendSeller(ctx, testUUID, credicarro.Seller{PersonType: "OUTRO"})
		},
		"pessoa física sem cpf": func(c *credicarro.Client) error {
			return c.Proposals.SendSeller(ctx, testUUID, individual)
		},
		"lojista sem cnpj": func(c *credicarro.Client) error {
			return c.Proposals.SendSeller(ctx, testUUID, company)
		},
		"decisão INFORMADO": func(c *credicarro.Client) error {
			return c.Proposals.SendSellerDecision(ctx, testUUID, credicarro.SellerDecisionInformed)
		},
		"conta com id inválido": func(c *credicarro.Client) error {
			return c.Proposals.SendSellerDepositAccount(ctx, "x", credicarro.SellerDepositAccount{})
		},
		"empresa com id inválido": func(c *credicarro.Client) error {
			return c.Proposals.SendSellerCompany(ctx, "x", credicarro.SellerCompany{})
		},
	}
	for name, call := range cases {
		call := call
		t.Run(name, func(t *testing.T) {
			client, api := newTestClient(t, nil)
			assertConfigurationError(t, call(client))
			if len(api.recorded()) != 0 {
				t.Fatal("nenhuma requisição deveria ser enviada")
			}
		})
	}
}

func TestSellerRoutesMapBusinessRuleCodes(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRaw(w, http.StatusUnprocessableEntity, `{"tipo":"Seller.Integration.SelfManaged","titulo":"Regra de negócio não atendida","status":422}`)
	})
	err := client.Proposals.RequestSellerNotification(context.Background(), testUUID, credicarro.SellerNotificationRequest{PersonType: credicarro.SellerPersonTypeCompany})
	var rule *credicarro.BusinessRuleError
	if !asBusinessRule(err, &rule) || rule.ErrorCode != "Seller.Integration.SelfManaged" {
		t.Fatalf("esperava BusinessRuleError, veio %T: %v", err, err)
	}
}

func TestSellerDepositAccountIsRetriedAndOtherSellerRoutesAreNot(t *testing.T) {
	ctx := context.Background()

	client, api := newTestClient(t, failThenSucceed(1, http.StatusServiceUnavailable, http.StatusNoContent, ``))
	if err := client.Proposals.SendSellerDepositAccount(ctx, testUUID, credicarro.SellerDepositAccount{AccountType: credicarro.DepositAccountTypeChecking}); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if reqs := api.recorded(); len(reqs) != 2 || reqs[0].Header.Get("Idempotency-Key") != "" {
		t.Fatalf("a conta do vendedor deveria ser repetida sem chave: %d requisições", len(reqs))
	}

	single := map[string]func(c *credicarro.Client) error{
		"notification": func(c *credicarro.Client) error {
			return c.Proposals.RequestSellerNotification(ctx, testUUID, credicarro.SellerNotificationRequest{PersonType: credicarro.SellerPersonTypeIndividual})
		},
		"seller": func(c *credicarro.Client) error {
			return c.Proposals.SendSeller(ctx, testUUID, credicarro.Seller{PersonType: credicarro.SellerPersonTypeIndividual, Cpf: "98765432100"})
		},
		"decision": func(c *credicarro.Client) error {
			return c.Proposals.SendSellerDecision(ctx, testUUID, credicarro.SellerDecisionAccepted)
		},
		"company": func(c *credicarro.Client) error {
			return c.Proposals.SendSellerCompany(ctx, testUUID, credicarro.SellerCompany{})
		},
	}
	for name, call := range single {
		call := call
		t.Run(name, func(t *testing.T) {
			client, api := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeRaw(w, http.StatusServiceUnavailable, `{}`) })
			_ = call(client)
			if reqs := api.recorded(); len(reqs) != 1 || reqs[0].Header.Get("Idempotency-Key") != "" {
				t.Fatalf("a rota não pode ser repetida nem ter chave: %d requisições", len(reqs))
			}
		})
	}
}

func TestProposalsGetMapsTheIntermediationSeller(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeRaw(w, http.StatusOK, intermediationProposalJSON) })

	p, err := client.Proposals.Get(context.Background(), testUUID)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !p.Intermediation {
		t.Fatal("Intermediation deveria ser true")
	}
	seller := p.Seller
	if seller == nil || seller.Document != "11222333000181" || seller.PersonType != credicarro.SellerPersonTypeCompany ||
		seller.Decision != credicarro.SellerDecisionAccepted || seller.DecisionDate != "2026-10-12T15:10:00-03:00" || seller.BiometryLink != "" {
		t.Fatalf("vendedor incorreto: %+v", seller)
	}
	if seller.ActiveStep == nil || seller.ActiveStep.Step != credicarro.ProposalStepCompanyDetails || seller.ActiveStep.StepName != "DADOS_EMPRESA" {
		t.Fatalf("etapa ativa do vendedor incorreta: %+v", seller.ActiveStep)
	}
	if len(seller.CompletedSteps) != 1 || seller.CompletedSteps[0].Step != credicarro.ProposalStepSellerAcceptance {
		t.Fatalf("etapas concluídas do vendedor incorretas: %+v", seller.CompletedSteps)
	}
	expectedCompany := &credicarro.SellerCompanyState{LegalName: "Loja Exemplo LTDA", TradeName: "Loja Exemplo", Cnpj: "11222333000181", OpeningDate: "2020-01-01"}
	if !reflect.DeepEqual(seller.Company, expectedCompany) {
		t.Fatalf("empresa incorreta: %+v", seller.Company)
	}
	if p.Buyer.PersonType != "" || p.Buyer.Company != nil {
		t.Fatal("campos do vendedor não se aplicam ao comprador")
	}

	actions := p.PendingActions()
	if len(actions) != 2 || actions[1].Participant != credicarro.ProposalParticipantSeller || actions[1].Kind != credicarro.PendingActionSendSellerCompany {
		t.Fatalf("ações incorretas: %+v", actions)
	}
}

func TestProposalsGetMapsTheIndividualSeller(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeRaw(w, http.StatusOK, `{"id_proposta":"`+testUUID+`","intermediacao":true,
 "vendedor":{"cpf":"98765432100","enum_biometria":1,"biometria":"SESSAO_CRIADA","tipo_pessoa":"FISICA","decisao":"INFORMADO",
   "link_biometria":"https://onboarding.exemplo.com/sessao/def456",
   "status_ativo":{"enum_etapa":13,"etapa":"ACEITE_VENDEDOR","enum_situacao":2,"situacao":"AGUARDANDO_CLIENTE","enum_responsavel_acao":1,"responsavel_acao":"CLIENTE"}}}`)
	})

	p, err := client.Proposals.Get(context.Background(), testUUID)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	seller := p.Seller
	if seller.Document != "98765432100" || seller.PersonType != credicarro.SellerPersonTypeIndividual || seller.Decision != credicarro.SellerDecisionInformed ||
		seller.BiometryLink != "https://onboarding.exemplo.com/sessao/def456" || seller.Company != nil ||
		seller.Biometry == nil || *seller.Biometry != credicarro.BiometryStatusSessionCreated {
		t.Fatalf("vendedor incorreto: %+v", seller)
	}
	actions := p.PendingActions()
	expected := []credicarro.PendingAction{{Participant: credicarro.ProposalParticipantSeller, Step: credicarro.ProposalStepSellerAcceptance, Kind: credicarro.PendingActionSendSellerDecision}}
	if !reflect.DeepEqual(actions, expected) {
		t.Fatalf("ações incorretas: %+v", actions)
	}
}

func TestPendingActionsForIntermediation(t *testing.T) {
	t.Run("loja na notificação do vendedor", func(t *testing.T) {
		p := &credicarro.ProposalDetails{Store: buyerWith(credicarro.ProposalStepSellerNotification, credicarro.ActionOwnerIntegrator)}
		actions := p.PendingActions()
		if len(actions) != 1 || actions[0].Participant != credicarro.ProposalParticipantStore || actions[0].Kind != credicarro.PendingActionNotifySeller {
			t.Fatalf("ações incorretas: %+v", actions)
		}
	})

	t.Run("conta de recebimento do vendedor e do comprador", func(t *testing.T) {
		p := &credicarro.ProposalDetails{
			Buyer:  buyerWith(credicarro.ProposalStepDepositAccount, credicarro.ActionOwnerIntegrator),
			Seller: buyerWith(credicarro.ProposalStepDepositAccount, credicarro.ActionOwnerIntegrator),
		}
		actions := p.PendingActions()
		if len(actions) != 2 || actions[0].Kind != credicarro.PendingActionSendDepositAccount || actions[1].Kind != credicarro.PendingActionSendSellerDepositAccount {
			t.Fatalf("ações incorretas: %+v", actions)
		}
	})

	t.Run("documentos e veículo do vendedor", func(t *testing.T) {
		p := &credicarro.ProposalDetails{Seller: buyerWith(credicarro.ProposalStepDocumentSubmission, credicarro.ActionOwnerIntegrator,
			credicarro.ProposalDocumentState{Type: credicarro.DocumentTypeCnpjCard, Status: credicarro.DocumentStatusPending})}
		actions := p.PendingActions()
		if len(actions) != 1 || actions[0].Participant != credicarro.ProposalParticipantSeller || actions[0].Kind != credicarro.PendingActionSendDocuments ||
			!reflect.DeepEqual(actions[0].DocumentTypes, []credicarro.DocumentType{credicarro.DocumentTypeCnpjCard}) {
			t.Fatalf("ações incorretas: %+v", actions)
		}

		p = &credicarro.ProposalDetails{Seller: buyerWith(credicarro.ProposalStepVehicleDetails, credicarro.ActionOwnerIntegrator)}
		if actions := p.PendingActions(); len(actions) != 1 || actions[0].Kind != credicarro.PendingActionSendVehicleDetails {
			t.Fatalf("ações incorretas: %+v", actions)
		}
	})

	t.Run("aceite do vendedor só enquanto aguarda o vendedor", func(t *testing.T) {
		p := &credicarro.ProposalDetails{Seller: buyerWith(credicarro.ProposalStepSellerAcceptance, credicarro.ActionOwnerNone)}
		if actions := p.PendingActions(); len(actions) != 0 {
			t.Fatalf("proposta encerrada não tem ação: %+v", actions)
		}
		p = &credicarro.ProposalDetails{Buyer: buyerWith(credicarro.ProposalStepSellerAcceptance, credicarro.ActionOwnerCustomer)}
		if actions := p.PendingActions(); len(actions) != 0 {
			t.Fatalf("ACEITE_VENDEDOR só vale para o vendedor: %+v", actions)
		}
	})
}

func TestWebhookEventMapsSellerDecisionReasonsAndSeller(t *testing.T) {
	for raw, expected := range map[string]credicarro.ProposalEventReason{
		"VENDEDOR_ACEITOU": credicarro.ProposalEventReasonSellerAccepted,
		"VENDEDOR_RECUSOU": credicarro.ProposalEventReasonSellerRefused,
	} {
		body := `{"id_proposta":"` + testUUID + `","enum_status":2,"status":"APROVADA","motivo_evento":"` + raw + `",
 "vendedor":{"cpf":null,"cnpj":"11222333000181","tipo_pessoa":"JURIDICA","decisao":"ACEITO",
   "status_ativo":{"enum_etapa":5,"etapa":"CONTA_RECEBIMENTO","enum_situacao":1,"situacao":"AGUARDANDO_ENVIO","enum_responsavel_acao":2,"responsavel_acao":"INTEGRADOR"},
   "empresa":null}}`
		event, err := credicarro.ParseWebhookEventUnverified([]byte(body))
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if event.EventReason == nil || *event.EventReason != expected {
			t.Fatalf("%s: motivo incorreto: %v", raw, event.EventReason)
		}
		if event.Seller == nil || event.Seller.Document != "11222333000181" || event.Seller.PersonType != credicarro.SellerPersonTypeCompany ||
			event.Seller.Decision != credicarro.SellerDecisionAccepted || event.Seller.Company != nil {
			t.Fatalf("vendedor incorreto: %+v", event.Seller)
		}
		actions := event.PendingActions()
		if len(actions) != 1 || actions[0].Kind != credicarro.PendingActionSendSellerDepositAccount {
			t.Fatalf("ações incorretas: %+v", actions)
		}
	}
}

func TestSellerTypesAreMaskedInEveryFormat(t *testing.T) {
	secrets := []string{"98765432100", "vendedor@exemplo.com", "99999-9999", "Maria da Silva", "123456", "def456"}
	values := []interface{}{
		credicarro.SellerNotificationRequest{PersonType: credicarro.SellerPersonTypeIndividual, Email: "vendedor@exemplo.com", PhoneNumber: "+55 (11) 99999-9999"},
		credicarro.Seller{PersonType: credicarro.SellerPersonTypeIndividual, Name: "Maria da Silva", Cpf: "98765432100", Email: "vendedor@exemplo.com", PhoneNumber: "+55 (11) 99999-9999"},
		credicarro.SellerDepositAccount{HolderDocument: "98765432100", BankCode: "001", Branch: "1234", AccountNumber: "123456", AccountDigit: "7"},
		credicarro.SellerCompany{LegalName: "Loja Exemplo LTDA", Cnpj: "11222333000181", Email: "vendedor@exemplo.com", PhoneNumber: "+55 (11) 99999-9999"},
		&credicarro.ProposalParticipantState{Document: "98765432100", BiometryLink: "https://onboarding.exemplo.com/sessao/def456"},
	}
	for _, value := range values {
		for _, text := range []string{fmt.Sprint(value), fmt.Sprintf("%+v", value), fmt.Sprintf("%#v", value)} {
			for _, secret := range secrets {
				if strings.Contains(text, secret) {
					t.Errorf("%T vazou %q em %q", value, secret, text)
				}
			}
		}
	}
}
