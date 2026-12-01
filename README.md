# Nexo MTR — PC

Aplicativo para controlar e monitorar um PC Windows pelo Nexo MTR Mobile.

## Instalar no Windows

Você precisa baixar apenas **um arquivo**:

1. abra **Releases**;
2. baixe `Nexo-MTR-Setup.exe`;
3. dê dois cliques no instalador;
4. no celular, abra Ajustes → Conectar meu PC e gere um código;
5. na tela **Nexo MTR**, digite o código e clique em **CONECTAR ESTE PC**.

Se fechar a janela, abra novamente pelo atalho **Nexo MTR** no Menu Iniciar ou na Área de Trabalho. O atalho abre diretamente o aplicativo gráfico, sem janela de CMD. Na aba **APLICATIVOS**, você pode adicionar os arquivos executáveis autorizados, remover itens e salvar a lista.

O instalador coloca os componentes internos na pasta correta, protege a conexão e configura a inicialização automática. Você não precisa baixar, mover ou executar os arquivos internos separadamente. Depois da primeira conexão, o Nexo MTR fica em segundo plano e pode ser aberto pelo ícone na área de notificação do Windows.

A versão atual ainda não possui assinatura de código do Windows, então o Windows pode mostrar o nome do arquivo como aplicativo de um editor desconhecido.

## O que já funciona

- telemetria real de uso, temperatura e consumo em watts quando o Windows ou o driver fornece o sensor; quando não fornece, o celular mostra `Indisponível`;
- RAM, VRAM, hardware e uptime;
- histórico de inicialização, encerramento e intervalos sem contato;
- abrir apenas aplicativos autorizados na configuração local;
- pedir fechamento normal dos apps, sem encerramento forçado;
- desligamento remoto com 45 segundos para cancelar;
- print pontual opcional, reduzido para até 1280×720 e removido da memória após o envio;
- relay opcional para Wake-on-LAN;
- configuração automática por código de uso único;
- atualização protegida por assinatura Ed25519.

O “agente” citado neste projeto não é uma IA: é apenas o processo leve que recebe os comandos autorizados do celular e envia as métricas do Windows.

O agente não abre porta no PC. Ele faz conexões HTTPS de saída para o servidor mobile. Tokens, MACs, configurações privadas e chaves de assinatura são ignorados pelo Git.

## Compilar para desenvolvimento

Para desenvolver ou compilar manualmente, instale uma versão atual e suportada do Go no Windows:

```powershell
./scripts/build.ps1
```

A publicação oficial é gerada automaticamente pelo GitHub Actions como `Nexo-MTR-Setup.exe`.

## Medir RAM e CPU

1. Inicie o agente e feche a tela de configuração.
2. Abra o Gerenciador de Tarefas → Detalhes.
3. Localize `nexo-mtr.exe` e adicione as colunas Memória e CPU.
4. Observe por 10 minutos em repouso e durante uma atualização do painel.
5. O limite de 150 MB vale para o agente.

O código define limite de memória do runtime em 48 MB, mas o consumo total precisa ser validado no Windows real.

## Wake-on-LAN

WoL é opcional. Quando o PC está desligado, este agente não está rodando. Por isso, o botão de ligar depende de um relay sempre ligado na mesma rede, como um Raspberry Pi ou mini-PC.

Na BIOS/UEFI, procure pelo manual da sua placa e por termos como:

- `Wake on LAN`, `Resume by LAN`, `Power On By PCI-E` ou `PME Event Wake Up`;
- `ErP` ou `Deep Sleep` — essas opções podem cortar a energia da placa de rede;
- suporte a despertar em S3/S4/S5.

No Windows:

1. Gerenciador de Dispositivos → Adaptadores de rede → Ethernet → Propriedades.
2. Em Avançado, ative `Wake on Magic Packet`, se existir.
3. Em Gerenciamento de Energia, permita que o dispositivo acorde o computador.
4. Teste primeiro a partir da suspensão.
5. Se o fabricante exigir, desative a Inicialização Rápida para testar o desligamento completo.

Não encaminhe UDP 7/9 diretamente da internet. Use o relay autenticado. Wi-Fi e alguns estados de energia não suportam WoL.

## Segurança

- O token do agente é protegido localmente com DPAPI do usuário do Windows.
- Comandos têm expiração e proteção contra repetição.
- Apps são uma lista local de caminhos `.exe`; não existe comando remoto de shell.
- O fechamento envia `WM_CLOSE` ao processo iniciado pelo Nexo.
- Atualizações exigem assinatura e versão crescente.

Licença ainda não definida.
