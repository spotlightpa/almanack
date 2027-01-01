module github.com/spotlightpa/almanack

go 1.27

toolchain go1.27.3

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/algolia/algoliasearch-client-go/v3 v3.32.1
	github.com/aws/aws-lambda-go v1.55.1
	github.com/aws/aws-sdk-go-v2/config v1.34.6
	github.com/aws/aws-sdk-go-v2/credentials v1.22.6
	github.com/aws/aws-sdk-go-v2/service/s3 v1.119.6
	github.com/carlmjohnson/flowmatic v0.23.4
	github.com/earthboundkid/assert v0.26.9
	github.com/earthboundkid/bytemap/v2 v2.24.1
	github.com/earthboundkid/crockford/v2 v2.26.1
	github.com/earthboundkid/emailx/v2 v2.24.1
	github.com/earthboundkid/errorx/v2 v2.25.1
	github.com/earthboundkid/flagx/v2 v2.26.1
	github.com/earthboundkid/gateway/v2 v2.26.1
	github.com/earthboundkid/mid v0.26.2
	github.com/earthboundkid/resperr/v2 v2.26.1
	github.com/earthboundkid/slackhook/v2 v2.25.1
	github.com/earthboundkid/versioninfo/v2 v2.24.1
	github.com/earthboundkid/xhtml v0.26.4
	github.com/gabriel-vasile/mimetype v1.4.17
	github.com/getsentry/sentry-go v0.50.1
	github.com/go-chi/chi/v5 v5.5.0
	github.com/go-logfmt/logfmt v0.6.1
	github.com/google/go-github/v53 v53.2.0
	github.com/gophertools/requests/v2 v2.26.0
	github.com/jackc/pgerrcode v0.0.0-20250907135507-afb5586c32a6
	github.com/jackc/pgx/v5 v5.14.1
	github.com/jackc/tern/v2 v2.4.3
	github.com/microcosm-cc/bluemonday v1.0.27
	github.com/tdewolff/minify/v2 v2.25.1
	gocloud.dev v0.51.0
	golang.org/x/exp/collection v0.0.0-20261221221335-b60be12c2001
	golang.org/x/net v0.65.0
	golang.org/x/oauth2 v0.38.0
	golang.org/x/text v0.45.0
	google.golang.org/api v0.319.0
	gopkg.in/Iwark/spreadsheet.v2 v2.0.0-20230915040305-7677e8164883
)

require (
	cloud.google.com/go/auth v0.24.8 // indirect
	cloud.google.com/go/auth/oauth2adapt v0.3.1 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	dario.cat/mergo v1.1.0 // indirect
	github.com/Masterminds/goutils v1.1.1 // indirect
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/Masterminds/sprig/v3 v3.3.0 // indirect
	github.com/ProtonMail/go-crypto v1.5.2 // indirect
	github.com/aws/aws-sdk-go-v2 v1.51.5 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.8.4 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.20 // indirect
	github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager v0.6.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.23 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.23 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.23 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.34 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.24 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.23 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.21.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.6 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.6 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.6 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.6 // indirect
	github.com/aws/smithy-go v1.34.0 // indirect
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/carlmjohnson/deque v0.23.1 // indirect
	github.com/carlmjohnson/requests v0.26.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/earthboundkid/deque/v2 v2.24.2 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/google/wire v0.7.0 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.26 // indirect
	github.com/googleapis/gax-go/v2 v2.27.1 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	github.com/huandu/xstrings v1.8.1 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/mitchellh/copystructure v1.2.0 // indirect
	github.com/mitchellh/reflectwalk v1.0.2 // indirect
	github.com/shopspring/decimal v1.6.0 // indirect
	github.com/spf13/cast v1.11.0 // indirect
	github.com/tdewolff/parse/v2 v2.25.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.73.0 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk v1.48.0 // indirect
	go.opentelemetry.io/otel/sdk/metric v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/grpc v1.86.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

exclude github.com/imdario/mergo v1.0.0

ignore (
	node_modules
	public
	src
)
