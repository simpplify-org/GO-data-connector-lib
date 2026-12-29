// Package contactses envia e-mail pelo serviço central (GO-contact-service, POST /api/v1/enviar)
// no lugar do AWS SES, com a mesma assinatura do cliente SES v2. Quem já envia por essa interface
// troca só o cliente: modelos, travas de ambiente e rastreio por id da mensagem continuam iguais.
package contactses

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
)

// Client fala com o serviço central de e-mail.
type Client struct {
	URL, Token, RemetenteID string
	HTTP                    *http.Client
}

// FromEnv monta o cliente a partir de CONTACT_MAIL_URL, CONTACT_MAIL_TOKEN e
// CONTACT_MAIL_REMETENTE_ID. Devolve nil se faltar alguma: o serviço segue no SES.
func FromEnv() *Client {
	c := &Client{
		URL:         strings.TrimRight(strings.TrimSpace(os.Getenv("CONTACT_MAIL_URL")), "/"),
		Token:       strings.TrimSpace(os.Getenv("CONTACT_MAIL_TOKEN")),
		RemetenteID: strings.TrimSpace(os.Getenv("CONTACT_MAIL_REMETENTE_ID")),
	}
	if c.URL == "" || c.Token == "" || c.RemetenteID == "" {
		return nil
	}
	return c
}

type pedido struct {
	RemetenteID      string            `json:"remetente_id"`
	Para             string            `json:"para"`
	CC               []string          `json:"cc,omitempty"`
	Assunto          string            `json:"assunto"`
	HTML             string            `json:"html"`
	ResponderPara    string            `json:"responder_para,omitempty"`
	ConfigurationSet string            `json:"configuration_set,omitempty"`
	Tags             map[string]string `json:"tags,omitempty"`
	// E-mails de sistema levam senha temporária, link e boleto: o histórico não guarda o corpo.
	GuardarHTML bool `json:"guardar_html"`
}

// SendEmail tem a assinatura de (*sesv2.Client).SendEmail. O remetente é o cadastrado no serviço
// central; o FromEmailAddress recebido é ignorado.
func (c *Client) SendEmail(ctx context.Context, in *sesv2.SendEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error) {
	if in == nil || in.Destination == nil || len(in.Destination.ToAddresses) != 1 {
		return nil, errors.New("contactses: informe exatamente um destinatário")
	}
	if len(in.Destination.BccAddresses) > 0 {
		return nil, errors.New("contactses: cópia oculta não é suportada")
	}
	if in.Content == nil || in.Content.Simple == nil || in.Content.Simple.Subject == nil ||
		in.Content.Simple.Body == nil || in.Content.Simple.Body.Html == nil {
		return nil, errors.New("contactses: só e-mail HTML simples é suportado")
	}
	p := pedido{
		RemetenteID: c.RemetenteID,
		Para:        in.Destination.ToAddresses[0],
		CC:          in.Destination.CcAddresses,
		Assunto:     aws.ToString(in.Content.Simple.Subject.Data),
		HTML:        aws.ToString(in.Content.Simple.Body.Html.Data),

		ConfigurationSet: aws.ToString(in.ConfigurationSetName),
	}
	if len(in.ReplyToAddresses) > 0 {
		p.ResponderPara = in.ReplyToAddresses[0]
	}
	for _, t := range in.EmailTags {
		if p.Tags == nil {
			p.Tags = map[string]string{}
		}
		p.Tags[aws.ToString(t.Name)] = aws.ToString(t.Value)
	}
	corpo, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/api/v1/enviar", bytes.NewReader(corpo))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	cliente := c.HTTP
	if cliente == nil {
		cliente = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return nil, fmt.Errorf("contactses: serviço de e-mail indisponível: %w", err)
	}
	defer resp.Body.Close()
	var r struct {
		MessageID string `json:"message_id"`
		Message   string `json:"message"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&r)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("contactses: envio recusado (%d): %s", resp.StatusCode, r.Message)
	}
	return &sesv2.SendEmailOutput{MessageId: aws.String(r.MessageID)}, nil
}
