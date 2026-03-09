# Desafio RPA doc9

Esse repositório possui a minha resolução do desafio de RPA promovido pela doc9, o README.md original pode ser encontrado [aqui](./docs/instructions.md)

Apliquei arquitetura hexagonal para facilitar a criação dos solvers, de modo que o main.go fique limpo.

---

## Como rodar:

> Certifique-se de ter docker compose & go v1.25.5+ instalados

Caso prefira e possua o Makefile, pode rodar com:
```bash
make solve
```

1. Inicialize o container:
```zsh
docker compose up -d
```

2. Extraia os certificados, como é pedido no README original:
```bash
docker cp rpa-challenge:/app/certs/client.pfx .
docker cp rpa-challenge:/app/certs/ca.crt .
```

> Senha do PFX: `test123`


3. Inicie o bot:
```zsh
go run ./cmd/bot
```

---

# Resoluções:

## Desafio Fácil:

Para o primeiro desafio, abri o site (https://localhost:3000) no browser para analisar e entender como a página funcionava, olhando o código fonte percebi que era um simples POST para https://localhost:3000/api/easy/login, com o seguinte payload:

```json
{
   "username": "",
   "password": "",
}
```

Dessa forma, peguei a URL, configurei o httpClient para aceitar certificado auto-assinado e fiz a requisição pelo proprio httpClient, com a intenção de usar o mínimo de recursos possível.

## Desafio Dificil:

Iniciei tentando abrir a página no browser, mas dessa vez, a necessidade do certificado me impediu. Para evitar instalar o certificado na minha máquina, decidi fazer a requisição usando CURL, busquei o comando em que é possível passar o certificado e executei no terminal:

```zsh
curl -v -k --cert-type P12 --cert client.pfx:test123 https://localhost:3001/
```

E obtive o seguinte resultado:

```html
<!DOCTYPE html><html><head><meta charset="UTF-8"><link rel="stylesheet" href="/css/style.css">
<title>Certificado Válido | RPA Challenge</title></head>
<body><div class="container" style="padding:4rem 0;text-align:center;">
   <h1 style="color:var(--green-neon);">🔒 Certificado digital aceito</h1>
   <p style="margin:1rem 0;">CN: <code>doc9-rpa-candidate</code></p>
   <p style="color:var(--text-muted);">Faça o login em <a href="https://localhost:3000/hard/" style="color:var(--cyan-neon);">https://localhost:3000/hard/</a> para completar o desafio.</p>
   </div></body></html>
```

Então, decidi fazer o óbvio e acessar agora https://localhost:3000/hard/, com o mesmo comando anterior, apenas trocando a URL, resultado:

CURL:
```
❯ curl -v -k --cert-type P12 --cert client.pfx:test123 https://localhost:3000/hard/ | pbcopy * Host localhost:3000 was resolved.
* IPv6: ::1
* IPv4: 127.0.0.1
  % Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                                 Dload  Upload   Total   Spent    Left  Speed
  0     0    0     0    0     0      0      0 --:--:-- --:--:-- --:--:--     0*   Trying [::1]:3000...
* Connected to localhost (::1) port 3000
* ALPN: curl offers h2,http/1.1
* (304) (OUT), TLS handshake, Client hello (1):
} [314 bytes data]
* (304) (IN), TLS handshake, Server hello (2):
{ [122 bytes data]
* (304) (IN), TLS handshake, Unknown (8):
{ [21 bytes data]
* (304) (IN), TLS handshake, Certificate (11):
{ [2800 bytes data]                                                                          * (304) (IN), TLS handshake, CERT verify (15):
{ [264 bytes data]
* (304) (IN), TLS handshake, Finished (20):                                                  { [52 bytes data]
* (304) (OUT), TLS handshake, Finished (20):
} [52 bytes data]
* SSL connection using TLSv1.3 / AEAD-AES256-GCM-SHA384 / [blank] / UNDEF
* ALPN: server accepted http/1.1
* Server certificate:
*  subject: C=BR; ST=SC; L=PortoAlegre; O=Doc9 Tecnologia; OU=Infra; CN=localhost
*  start date: Feb 27 00:19:42 2026 GMT
*  expire date: Feb 25 00:19:42 2036 GMT
*  issuer: C=BR; ST=SC; L=PortoAlegre; O=Doc9 Tecnologia; OU=Engenharia; CN=Doc9 Root CA
*  SSL certificate verify result: self signed certificate in certificate chain (19), continuing anyway.
* using HTTP/1.x
> GET /hard/ HTTP/1.1
> Host: localhost:3000
> User-Agent: curl/8.7.1
> Accept: */*
>                                                                                            * Request completely sent off
< HTTP/1.1 200 OK
< X-Powered-By: Express                                                                      < Set-Cookie: session_id=2f6a2a26-1868-4b70-9257-184d79a076cf; Path=/; HttpOnly; Secure; SameSite=None
< Accept-Ranges: bytes
< Cache-Control: public, max-age=0
< Last-Modified: Thu, 26 Feb 2026 23:57:28 GMT
< ETag: W/"1ead-19c9c62d240"                                                                 < Content-Type: text/html; charset=UTF-8
< Content-Length: 7853
< Date: Sat, 07 Mar 2026 16:36:49 GMT
< Connection: keep-alive
< Keep-Alive: timeout=5
<
{ [7853 bytes data]
100  7853  100  7853    0     0   342k      0 --:--:-- --:--:-- --:--:--  348k
* Connection #0 to host localhost left intact
```
Observando o resultado do CURL pude notar que ele seta o cookie do navegador para um token: `Set-Cookie: session_id=2f6a2a26-1868-4b70-9257-184d79a076cf`

Então, para fazer o GET final para https://localhost:3000/api/hard/login, precisamos salvar o cookie gerado, poderia ter simplesmente feito isso na mão, mas pensando em sistemas reais que podem trocar os nomes dos cookies, a solução ideal é usar CookieJar para isso.  

Somente pagina HTML:
```html
<!DOCTYPE html>
<html lang="pt-BR">

<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">                       <title>Teste Difícil — Certificado Digital + Hash | RPA Challenge</title>
    <meta name="description"
        content="Teste de automação nível difícil: certificado digital mTLS + challenge hash dinâmico.">
    <link rel="stylesheet" href="/css/style.css">
</head>

<body>

    <nav class="navbar">
        <div class="container">
            <a href="/" class="nav-logo">&gt;_ RPA_CHALLENGE<span class="blink">|</span></a>
            <ul class="nav-links">
                <li><a href="/">Home</a></li>
                <li><a href="/easy/">Fácil</a></li>
                <li><a href="/hard/" class="active">Difícil</a></li>
                <li><a href="/extreme/">Extremo</a></li>
            </ul>
        </div>
    </nav>

    <section class="hero" style="padding:4rem 0 2rem;">
        <div class="container">
            <span class="card-badge badge-hard" style="font-size:0.8rem;">Nível 2</span>
            <h1 class="fade-in" style="font-size:2.4rem; margin-top:0.8rem;">Certificado Digital + Hash</h1>
            <p class="fade-in delay-1">
                Login protegido por certificado digital e challenge dinâmico gerado por JavaScript.
            </p>
        </div>
    </section>

    <section class="container-sm" style="padding-bottom:4rem;">

        <!-- Challenge Display -->
        <div class="challenge-display fade-in delay-1" id="challengeBox">
            <div class="label">🔑 Challenge Hash (gerado por JS a cada 30s)</div>
            <div class="value" id="challengeValue">Gerando challenge...</div>
        </div>

        <!-- Login Form -->
        <div class="login-box box-hard fade-in delay-2">
            <h2>🔐 Autenticação — Etapa 1: Credenciais</h2>
            <p class="desc">
                Após validar credenciais + challenge, você será redirecionado para validação do certificado digital.
            </p>
                                                                                                         <div id="alert" class="alert" role="alert"></div>

            <form id="loginForm">
                <div class="form-group">
                    <label class="form-label" for="username">Usuário</label>
                    <input type="text" id="username" name="username" class="form-input" placeholder="Digite seu usuário"
                        autocomplete="off" required>
                </div>
                <div class="form-group">
                    <label class="form-label" for="password">Senha</label>
                    <input type="password" id="password" name="password" class="form-input"
                        placeholder="Digite sua senha" required>
                </div>
                <!-- Hidden fields -->
                <input type="hidden" id="challenge" name="challenge">
                <input type="hidden" id="timestamp" name="timestamp">
                <input type="hidden" id="nonce" name="nonce">

                <button type="submit" id="submitBtn" class="btn btn-primary btn-block">
                    Autenticar
                </button>
            </form>

            <div style="margin-top:1.5rem;">
                <table class="info-table">
                    <tr>
                        <td>Usuário</td>
                        <td><code>operator</code></td>
                    </tr>
                    <tr>
                        <td>Senha</td>
                        <td><code>cert#Secure2026</code></td>
                    </tr>
                </table>
            </div>
        </div>

        <!-- Cert download -->
        <div class="download-box" style="margin-top:2rem;">
            <p>📜 Certificado digital de teste:</p>
            <a href="/download/certs/client.pfx" class="btn btn-primary btn-sm">⬇ Download client.pfx</a>                                                                                             <a href="/download/certs/ca.crt" class="btn btn-outline btn-sm" style="margin-left:0.5rem;">⬇ CA                                                                                              Certificate</a>                                                                          <p style="margin-top:0.8rem; font-size:0.8rem; color:var(--text-muted);">                        Senha do PFX: <code style="color:var(--green-neon);">test123</code>                      </p>
        </div>
    </section>
                                                                                                 <footer class="footer">
        <div class="container">
            <p>&gt;_ built for hackers, by hackers // 2026</p>
        </div>
    </footer>

    <!-- Challenge generation — JS claro e explícito -->
    <script>
        // Gera o challenge hash via SHA-256 no client
        // O servidor valida recalculando o mesmo hash
        const CHALLENGE_SECRET = 'rpa_hard_challenge_2026';

        async function sha256(message) {
            const encoder = new TextEncoder();
            const data = encoder.encode(message);
            const hash = await crypto.subtle.digest('SHA-256', data);
            return Array.from(new Uint8Array(hash))
                .map(b => b.toString(16).padStart(2, '0'))
                .join('');
        }

        async function generateChallenge() {
            const timestamp = Date.now().toString();
            const nonce = Math.random().toString(36).substring(2, 18);
            const challenge = await sha256(timestamp + nonce + CHALLENGE_SECRET);

            document.getElementById('challengeValue').textContent = challenge;
            document.getElementById('challenge').value = challenge;
            document.getElementById('timestamp').value = timestamp;
            document.getElementById('nonce').value = nonce;
        }

        generateChallenge();
        setInterval(generateChallenge, 30000);
    </script>

    <script>
        // Form submit — posts to port 3000 (this server), then redirects to port 3001 for cert
        const form = document.getElementById('loginForm');
        const alertEl = document.getElementById('alert');
        const submitBtn = document.getElementById('submitBtn');

        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            submitBtn.disabled = true;
            submitBtn.innerHTML = '<span class="spinner"></span> Verificando...';
            alertEl.className = 'alert';

            try {
                const res = await fetch('/api/hard/login', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        username: document.getElementById('username').value,
                        password: document.getElementById('password').value,
                        challenge: document.getElementById('challenge').value,
                        timestamp: document.getElementById('timestamp').value,
                        nonce: document.getElementById('nonce').value
                    })
                });

                const data = await res.json();

                if (data.success) {
                    alertEl.className = 'alert alert-success show';
                    alertEl.innerHTML = `
                    ✅ <strong>${data.message}</strong><br>
                    <small>Redirecionando em 2s... (TTL: ${data.ttl_seconds}s)</small>
                `;
                    // Auto-redirect to port 3001 for certificate validation
                    setTimeout(() => {
                        window.location.href = data.redirect;
                    }, 2000);
                } else {
                    alertEl.className = 'alert alert-error show';
                    alertEl.innerHTML = `❌ <strong>${data.message}</strong>`;
                }
            } catch (err) {
                alertEl.className = 'alert alert-error show';
                alertEl.innerHTML = `❌ Erro: ${err.message}`;
            }

            submitBtn.disabled = false;
            submitBtn.innerHTML = 'Autenticar';
        });
    </script>
</body>
* Connection #0 to host localhost left intact
</html>%
```

Observando o HTML completo da página, é possível identificar a forma que o javascript atua, ele gera um SHA-256 da hora atual + um número aleatório  + palavra secreta através da função abaixo:
```js
async function generateChallenge() {
   const timestamp = Date.now().toString();
   const nonce = Math.random().toString(36).substring(2, 18);
   const challenge = await sha256(timestamp + nonce + CHALLENGE_SECRET);

   document.getElementById('challengeValue').textContent = challenge;
   document.getElementById('challenge').value = challenge;
   document.getElementById('timestamp').value = timestamp;
   document.getElementById('nonce').value = nonce;
}
```

Entendendo isso, fiz uma função em go que atua da mesma maneira, gerando o payload:
```go
func (h *HardChallengeSolverAdapter) generateChallenge() Payload {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	nonce := fmt.Sprintf("%x", rand.Int63())[:16]
	hash := sha256.Sum256([]byte(timestamp + nonce + secret))
	challenge := fmt.Sprintf("%x", hash)

	payload := Payload{
		Username:  h.user,
		Password:  h.pass,
		Timestamp: timestamp,
		Nonce:     nonce,
		Challenge: challenge,
	}

	return payload
}
```

Com o payload pronto, o próximo passo foi configurar o transporte mTLS, como o arquivo .pfx fornecido contém a cadeia completa, utilizei a lib go-pkcs12 para evitar erros de leitura de múltiplos safe bags.

Além disso, injetei o CookieJar no http.Client porque o servidor da porta 3000 emite um session_id que deve ser apresentado na porta 3001 durante o handshake para que o servidor reconheça a sessão autenticada.

```go
func createMTLSClient(pfxPath, pfxPassword, caPath string) (*http.Client, error) {
	pfxData, err := os.ReadFile(pfxPath)
	if err != nil {
		return nil, err
	}

	privateKey, certificate, _, err := pkcs12.DecodeChain(pfxData, pfxPassword)
	if err != nil {
		return nil, err
	}

	clientCert := tls.Certificate{
		Certificate: [][]byte{certificate.Raw},
		PrivateKey:  privateKey,
	}

	caData, err := os.ReadFile(caPath)
	if err != nil {
		return nil, err
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caData)

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{clientCert},
		RootCAs:            caCertPool,
		InsecureSkipVerify: true,
	}

	jar, _ := cookiejar.New(nil)

	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
		Jar: jar,
	}, nil
}

```

Na etapa final, identifiquei um comportamento interessante, o auth_token recebido por JSON na porta 3000 serve apenas como um ticket de redirecionamento, o token de conclusão real do desafio é gerado pelo servidor da porta 3001 apenas após a validação do certificado digital mTLS.

Vendo o html de sucesso retornado, notei que o sistema renderiza o token final de forma intencionalmente truncada com reticências. Como o hash completo não é exposto em headers, cookies ou código fonte, concluí que o objetivo da avaliação neste nível era extrair exatamente a informação visual apresentada na tela para o usuário final.

Para capturar esse token e o tempo de execução, realizei uma leitura bruta do buffer de resposta HTML e apliquei regex para extrair os dados das tags.

Clique [aqui](./internal/adapters/solvers/hard.go) para ver a solução completa do desafio Hard.

## Desafio Extremo:

Iniciei abrindo a página no browser, apertando F12 para inspecionar a página e entender a lógica de reequisições, percebi que:

1. Inicia enviando um POST https://localhost:3000/api/extreme/init, com body vazio, o retorno é algo como:
```json
{
    "success":true,
    "session_id":"c3b93d96-d141-4975-9285-688d67c4e99c",
    "ws_ticket":"81fb9e3016b6e688ee80dafff58c3d36743f7de60f00c400",
    "message":"Sessão iniciada. Conecte-se ao WebSocket com o ticket fornecido."
}
```

Então, para ter certeza de que o endpoint não precisava de cookies específicos ou algo do tipo, fiz um curl:
```zsh
curl -k -X POST https://localhost:3000/api/extreme/init/
```
```json
{"success":true,"session_id":"afcf7311-f194-44bc-8871-9df23f322ff3","ws_ticket":"bffad998d7c6403e08b1977815cab393a540940b4aaa7fe6","message":"Sessão iniciada. Conecte-se ao WebSocket com o ticket fornecido."}
```

Com isso entendido, preparei o meu solver para realizar a primeira requisição:
```go
req, _ := http.NewRequest("POST", e.baseURL, nil)

resp, err := e.client.Do(req)
if err != nil {
    return "", "", err
}
defer resp.Body.Close()

var initResponse InitResponse
err = json.NewDecoder(resp.Body).Decode(&initResponse)
if err != nil {
    return "", "", err
}

u, _ := url.Parse(e.baseURL)
for _, c := range e.client.Jar.Cookies(u) {
    fmt.Println(c)
}

return initResponse.SessionId, initResponse.Message, nil
```

2. Agora, parti para entender a conexão com os websockets, abri a página, tentei ler o script, mas estava ofuscado.

Como o código estava ofuscado com alguma ferramenta parecida com o javascript-obfuscator, percebi que tentar ler e desofuscar aquilo seria perda de tempo. Fui pelo caminho mais simples, abri a aba Network do navegador, filtrei por WS e inspecionei as mensagens trocadas logo após a conexão inicial.

```json
{"type":"pow_challenge","prefix":"ed917cfe1ee50074","difficulty":5,"message":"Encontre um nonce (string) tal que SHA256(prefix + nonce) comece com 00000 (5 zeros). Envie como JSON: {\"nonce\": \"seu_nonce\"}"}
```

Em vez de deixar o navegador processando isso em JavaScript até travar a página, implementei o brute force do algoritmo SHA-256 direto no Go:

```go
func solvePoW(difficult int, prefix string) string {
	target := strings.Repeat("0", difficult)
	var nonce int64 = 0

	for {
		nonceStr := strconv.FormatInt(nonce, 10)

		data := prefix + nonceStr
		hash := sha256.Sum256([]byte(data))
		hashHex := hex.EncodeToString(hash[:])

		if strings.HasPrefix(hashHex, target) {
			return nonceStr
		}

		nonce++
	}
}
```

Enviando a resposta pelo WebSocket com o nonce correto, o servidor me retornou um intermediate_token. O passo seguinte foi fazer um POST na rota /api/extreme/verify-token passando esse token junto com o session_id.

O servidor me respondeu com um payload criptografado com AES-256-CBC, avisando que a chave para decriptar seria o SHA-256 do session_id concatenado com a string extreme_secret_key. O resultado dessa decriptação seria um OTP necessário para o login final.

Foi aqui que encontrei meu maior problema no desafio, o payload final possuía um JSON embutido. Dessa forma, precisei converter o json, ai sim enviar o otp.


```go
func decrypt(payload string, key []byte) (string, error) {
	parts := strings.Split(payload, ":")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid payload")
	}

	iv, err := hex.DecodeString(parts[0])
	if err != nil {
		return "", err
	}
	ciphertext, err := hex.DecodeString(parts[1])
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertext, ciphertext)

	paddingLen := int(ciphertext[len(ciphertext)-1])
	if paddingLen < 1 || paddingLen > aes.BlockSize {
		return "", fmt.Errorf("padding PKCS7 invalid")
	}

	for i := len(ciphertext) - paddingLen; i < len(ciphertext); i++ {
		if int(ciphertext[i]) != paddingLen {
			return "", fmt.Errorf("padding PKCS7 invalid")
		}
	}

	plaintext := ciphertext[:len(ciphertext)-paddingLen]

	var decryptedJSON struct {
		Otp  string `json:"otp"`
		Hint string `json:"hint"`
	}
	if err := json.Unmarshal([]byte(plaintext), &decryptedJSON); err != nil {
		return "", err
	}
	return decryptedJSON.Otp, nil
}
```

Agora, tendo o OTP, pude fazer a requisição final, clique [aqui](./internal/adapters/solvers/extreme.go) para ver a solução completa do desafio extreme.