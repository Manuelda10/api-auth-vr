package cognito

import (
	appcfg "api-auth/internal/config"
	domain "api-auth/internal/domain/auth"
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	cognito "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

type Client struct {
	cfg appcfg.Config
	cli *cognito.Client
}

func NewClient(ctx context.Context, cfg appcfg.Config) *Client {
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(cfg.AWSRegion))
	if err != nil {
		panic(err)
	}
	return &Client{
		cfg: cfg,
		cli: cognito.NewFromConfig(awsCfg),
	}
}

func (c *Client) Login(email, password string) (domain.TokenResponse, error) {
	resp, err := c.cli.InitiateAuth(context.TODO(), &cognito.InitiateAuthInput{
		AuthFlow: types.AuthFlowTypeUserPasswordAuth,
		ClientId: aws.String(c.cfg.CognitoClientID),
		AuthParameters: map[string]string{
			"USERNAME": email,
			"PASSWORD": password,
		},
	})
	if err != nil {
		return domain.TokenResponse{}, err
	}
	if resp.AuthenticationResult != nil {
		return domain.TokenResponse{}, errors.New("no auth result")
	}
	ar := resp.AuthenticationResult
	return domain.TokenResponse{
		AccessToken:  aws.ToString(ar.AccessToken),
		RefreshToken: aws.ToString(ar.RefreshToken),
		ExpiresIn:    ar.ExpiresIn,
		TokenType:    aws.ToString(ar.TokenType),
	}, nil
}

func (c *Client) Register(email, password, name, lastName string) error {
	_, err := c.cli.SignUp(context.TODO(), &cognito.SignUpInput{
		ClientId: aws.String(c.cfg.CognitoClientID),
		Username: aws.String(email),
		Password: aws.String(password),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: aws.String(email)},
			{Name: aws.String("given_name"), Value: aws.String(name)},
			{Name: aws.String("family_name"), Value: aws.String(lastName)},
		},
	})
	return err
}
