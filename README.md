# Nexo MTR — PC

Agente portátil e leve para controlar e monitorar um PC Windows pelo PWA Nexo MTR.

## Baixar no Windows

A versão pronta fica em **Releases**, sem precisar instalar Go nem compilar o código:

1. abra a versão **Nexo MTR para Windows — beta atual**;
2. baixe `Nexo-MTR-Windows-x64.zip`;
3. extraia todos os arquivos para uma pasta fixa;
4. execute `Configurar.cmd` e importe o arquivo privado gerado pelo Nexo MTR Mobile;
5. depois da configuração, use `Iniciar.cmd` ou `nexo-mtr.exe`.

O pacote contém o agente `nexo-mtr.exe`, o atualizador `nexo-update.exe` e os arquivos de configuração necessários. O Windows pode avisar que a beta ainda não possui assinatura de código.

## O que já funciona

- telemetria binária de CPU, RAM, GPU, VRAM, hardware e uptime;
- histórico de inicialização, encerramento e intervalos sem contato;
- abrir apenas aplicativos autorizados na configuração local;
- pedir fechamento normal dos apps, sem encerramento forçado;
- desligamento remoto com 45 segundos para cancelar;
- print pontual opcional, reduzido para até 1280×720 e removido da memória após o envio;
- relay opcional para Wake-on-LAN;
- configuração visual sob demanda com `nexo-mtr.exe --setup`;
- atualizador que aceita apenas pacotes assinados com Ed25519.

O agente não abre porta no PC. Ele faz conexões HTTPS de saída para o servidor mobile. Tokens, MACs, configurações privadas e chaves de assinatura são ignorados pelo Git.

## Compilar

Para desenvolver ou compilar manualmente, instale uma versão atual e suportada do Go no Windows. No PowerShell:

```powershell
./scripts/build.ps1
```

Os arquivos portáteis ficam em `bin/`. Copie a pasta para um local fixo, abra `Configurar.cmd`, importe o arquivo privado gerado pelo PWA e selecione os apps permitidos.

## Medir RAM e CPU

1. Inicie o agente e feche a tela de configuração.
2. Abra o Gerenciador de Tarefas → Detalhes.
3. Localize `nexo-mtr.exe` e adicione as colunas Memória e CPU.
4. Observe por 10 minutos em repouso e durante uma atualização do painel.
5. O limite de 150 MB vale para o agente, sem contar a janela PowerShell da configuração.

O código define limite de memória do runtime em 48 MB, mas o consumo total precisa ser validado no Windows real. O projeto ainda é beta e não recebeu assinatura de código do Windows.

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

Licença ainda não definida. Não redistribua binários como versão oficial antes da primeira auditoria e dos testes no Windows.
