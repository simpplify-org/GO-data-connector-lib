package contactses

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
)

func entrada() *sesv2.SendEmailInput {
	return &sesv2.SendEmailInput{
		Destination:          &types.Destination{ToAddresses: []string{"a@x.com"}, CcAddresses: []string{"b@x.com"}},
		ReplyToAddresses:     []string{"r@x.com"},
		ConfigurationSetName: aws.String("cs"),
		EmailTags:            []types.MessageTag{{Name: aws.String("kind"), Value: aws.String("boleto")}},
		Content: &types.EmailContent{Simple: &types.Message{
			Subject: &types.Content{Data: aws.String("oi")},
			Body:    &types.Body{Html: &types.Content{Data: aws.String("<p>1</p>")}},
		}},
	}
}

func TestSendEmail(t *testing.T) {
	var recebido pedido
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/enviar" || r.Header.Get("Authorization") != "Bearer tk" {
			w.WriteHeader(401)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&recebido)
		_, _ = w.Write([]byte(`{"message_id":"m-1","status":"enviado"}`))
	}))
	defer s.Close()
	out, err := (&Client{URL: s.URL, Token: "tk", RemetenteID: "rem"}).SendEmail(context.Background(), entrada())
	if err != nil || aws.ToString(out.MessageId) != "m-1" {
		t.Fatalf("out=%v err=%v", out, err)
	}
	if recebido.Para != "a@x.com" || len(recebido.CC) != 1 || recebido.ResponderPara != "r@x.com" ||
		recebido.Tags["kind"] != "boleto" || recebido.ConfigurationSet != "cs" || recebido.GuardarHTML {
		t.Fatalf("pedido=%+v", recebido)
	}
	if _, err := (&Client{URL: s.URL, Token: "errado", RemetenteID: "rem"}).SendEmail(context.Background(), entrada()); err == nil {
		t.Fatal("esperava recusa")
	}
}

func TestFromEnvIncompleto(t *testing.T) {
	t.Setenv("CONTACT_MAIL_URL", "http://x")
	t.Setenv("CONTACT_MAIL_TOKEN", "")
	if FromEnv() != nil {
		t.Fatal("deveria ficar desligado")
	}
}
