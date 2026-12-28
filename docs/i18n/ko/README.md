<p align="center">
  <img src="../../../docs/assets/nofx-banner.svg" alt="nofx — 거래하는 지능. 직접 운영하는 오픈 트레이딩 시스템." width="100%"/>
</p>

<p align="center">
  <a href="#frontier">Frontier</a> ·
  <a href="#run-locally">시작하기</a> ·
  <a href="#documentation">문서</a> ·
  <a href="#community">커뮤니티</a>
</p>

<p align="center">
  <a href="https://github.com/NoFxAiOS/nofx/stargazers"><img src="https://img.shields.io/github/stars/NoFxAiOS/nofx?style=flat&labelColor=192434&color=295BE8" alt="GitHub stars"></a>
  <a href="../../../LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-295BE8?style=flat&labelColor=192434" alt="License: AGPL-3.0"></a>
  <a href="https://t.me/nofx_dev_community"><img src="https://img.shields.io/badge/telegram-community-295BE8?style=flat&labelColor=192434&logo=telegram&logoColor=white" alt="Telegram community"></a>
</p>

<p align="center">
  <a href="../../../README.md">English</a> ·
  <a href="../zh-CN/README.md">中文</a> ·
  <a href="../ja/README.md">日本語</a> ·
  <strong>한국어</strong> ·
  <a href="../ru/README.md">Русский</a> ·
  <a href="../uk/README.md">Українська</a> ·
  <a href="../vi/README.md">Tiếng Việt</a>
</p>

NOFX는 직접 컴퓨터에서 운영하는 오픈소스 트레이딩 시스템입니다. **Frontier**로 AI와 거래를 검토하고 차트에서 진입을 비교한 뒤 주문을 직접 승인하세요. **Autopilot**로 전략을 계속 실행할 수 있습니다. 둘 다 설정한 모델과 거래소 계정을 사용합니다.

[Vergex](https://vergex.trade)와 함께 만들었습니다. AI와 데이터 접근은 [Claw402](https://claw402.ai)를 통해.

## 로컬 실행

**한 줄 설치 — Linux / macOS**

Compose와 함께 Docker를 설치하고 시작 한 뒤 실행:

```bash
curl -fsSL https://raw.githubusercontent.com/NoFxAiOS/nofx/main/install.sh | bash
```

데스크톱 브라우저에서 **http://127.0.0.1:3000** 을 엽니다.

인스톨러는 없는 환경 키를 생성하고 게시된 Docker 이미지로 NOFX를 시작합니다. Go나 Node.js 설정은 필요 없습니다. [첫 세션](#your-first-session)으로 이어가거나 [소스 빌드와 기타 옵션](#source-builds-and-other-options)을 보세요.

## Frontier

차트, 대화, 그리고 주문 전에 검토할 수 있는 거래.

1. **시장 선택.** 거래량이 큰 종목을 둘러보거나 거래소 심볼을 검색하거나 Binance AI500 목록을 사용하세요. 거래소가 지원하면 주식 연결 시장도 나타납니다.
2. **진입 방식 비교.** market, limit, 가중 ladder, TWAP 플랜을 요청하세요. 진입가, 손절, 목표, 레버리지, 포지션 가치, 예상 마진을 한눈에 봅니다.
3. **검토 후 거래.** 플랜을 선택해 차트를 집중하세요. 현재 계정과 주문 세부사항을 검토한 뒤 명시적으로 실행을 승인합니다.
4. **포지션 관리.** 차트 아래 라이브 포지션과 거래소 주문을 확인하고, 수동 진입과 포지션.close를 제어합니다.

Frontier는 **Binance USDT 무기한, Hyperliquid, OKX, Bitget**을 지원합니다. 실행 계정을 연결하기 전에 공개 시장을 둘러볼 수 있으며, 거래에는 일치하는 계정이 필요합니다. 플랜 생성은 주문을 보내지 않습니다.

| 진입 | 동작 |
| :---- | :----------- |
| **Market** | 승인 후 사용 가능한 시장가로 진입; 표시된 진입가는 추정치입니다. |
| **Limit** | 선택한 가격으로 진입 주문을 보냅니다. |
| **Ladder** | 포지션을 가중 가격 레벨로 나눕니다. |
| **TWAP** | 승인된 가격 범위 내에서 시간에 걸쳐 유한 주문.series를 방출합니다. |

Limit 주문과 예약 슬lice는 미체결로 남을 수 있습니다. [실행 세부사항과 복구](../../../docs/features/trade-planning.md).

## Autopilot

계속 실행하고 싶은 전략은 모델, 거래소 계정, 전략으로 트레이더를 설정하세요. Autopilot는 시장을 읽고 판단하고 NOFX 거래소 런타임으로 주문을 라우팅합니다. 대시보드는 포지션, 성과, 판단 기록을 보여줍니다.

**Frontier는 거래마다 승인이 필요합니다. Autopilot는 실행 중 거래를 낼 수 있습니다.** Autopilot 시작/중지는 별개 동작입니다.

| 워크스페이스 | 하는 일 |
| :-------- | :---------------- |
| **Config** | 모델 연결, AI 지갑 자금, 트레이딩 계정 관리. |
| **Frontier** | 시장 탐색, 진입 플랜 비교, 검토된 주문 실행. |
| **Dashboard** | 실행 중 트레이더, 포지션, 판단 기록 추적. |
| **Strategy** | 시장 선택, 지표, 사이징, 거래 지시 설정. |
| **Leaderboard** | 게시된 트레이더 성과 비교. |

## 첫 세션

1. **로컬 계정 만들기.** 방금 시작한 인스턴스에 로그인하세요.
2. **Config에서 AI 설정.** 모델을 고르세요. Claw402에서는 AI 수수료 지갑을 만들거나 가져오고, 개인 키를 저장하고 주소를 **Base 위 USDC**로 자금하세요. 이 잔액이 모델과 유료 데이터 요청을 지불합니다.
3. **트레이딩 계정 추가.** 쓸 거래소를 연결하세요. 계정 자본과 가용 잔액을 확인하세요. 트레이딩 자금은 AI 수수료 지갑과 분리됩니다.
4. **Frontier 열기.** 거래소, 계정, 시장을 선택하세요. 플랜을 생성하고 차트에서 비교한 뒤 준비되면 주문을 검토하세요.

연속 거래는 Autopilot를 별도 설정·시동하세요.

### 인스톨러 기반 설치 업데이트

활성 Autopilot 트레이더를 멈추고 진행 중인 Frontier 실행을 검토한 뒤, 설치 디렉토리(기본 `~/nofx`)에서 실행:

```bash
docker compose pull
docker compose up -d
```

업그레이드 시 `.env`와 `data/` 디렉토리를 유지하세요; 설정, 암호화 재료, 저장된 앱 상태가 있습니다.

재시작 후 거래소에서 포지션과 주문을 확인하고, 주의가 필요하다고 표시된 실행을 정산한 뒤 다음 거래를 넣으세요. 프로세스를 멈춰도 포지션은 닫히지 않습니다.

## 소스 빌드와 기타 옵션

<details>
<summary>개발자: 소스에서 빌드와 업데이트</summary>

NOFX를 개발하거나 게시된 이미지 업데이트 전 소스 변경을 테스트할 때 사용하세요. Git과 Compose 포함 Docker를 설치하고 Docker를 시작:

```bash
git clone --recurse-submodules https://github.com/NoFxAiOS/nofx.git
cd nofx
./start.sh start --build
```

시작 스크립트는 필요 시 `.env`를 만들고 없는 암호화 키를 생성합니다. 서브모듈 없이 클론하면 빌드 전 `git submodule update --init web/vendor/charting`을 실행하세요. TradingView 차트 자식은 해당 라이선스를 따릅니다; [차트 통합 노트](../../../docs/features/trade-planning.md#harness-chart-and-plugins) 참조.

소스 설치를 업데이트하려면 활성 Autopilot 트레이더를 멈추고 진행 중 Frontier 실행을 검토한 뒤:

```bash
git pull --ff-only
git submodule update --init web/vendor/charting
./start.sh start --build
```

</details>

<details>
<summary>Windows, Railway, 원격 배포</summary>

**Windows**

Docker Desktop과 WSL2 같은 Bash 환경을 쓰고 위 한 줄 인스톨러를 실행하세요.

**Railway**

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/nofx?referralCode=nofx)

**원격 배포**

모든 Compose 구성(소스, 프로덕션, stable)은 프론트와 API를 기본 `127.0.0.1`에 바인드합니다. 원격 접근은 SSH 터널(`ssh -N -L 3000:127.0.0.1:3000 user@your-server` 후 `http://127.0.0.1:3000` 열기) 또는 인증된 HTTPS 리버스 프록시를 쓰세요. 자동 인증서 HTTPS에는 `docker-compose.https.yml` 오버레이를 더하세요([원격 접근, HTTPS, 첫 실행 설정](../../../docs/getting-started/https.md)). 첫(오너) 계정 생성은 서버 로그에 인쇄된 설정 토큰(`docker compose logs nofx | grep "Setup token"`) 또는 설정한 `NOFX_SETUP_TOKEN`이 필요하므로, 도달만으로 인스턴스를 차지할 수 없습니다.

네이티브 Go 서버도 기본 `127.0.0.1`(`NOFX_API_BIND_ADDRESS`). Docker는 내부 인터페이스에서 명시적으로 리스닝해 프론트 프록시가 닿게 하며, `NOFX_BIND_ADDRESS`가 호스트 게시 포트를 독립적으로 제어합니다.

**업그레이드 공지:** 새 Compose 구성으로 컨테이너 재생성 시Previously 게시된 포트가 loopback 전용이 될 수 있습니다. 터널/HTTPS 프록시를 먼저 설정하세요; 오래된 URL만 위해 공개 평문 HTTP로 되돌리지 마세요. `NOFX_BIND_ADDRESS`는 보안된 네트워크 배포의 명시적 오버라이드입니다. TLS는 브라우저-프록시 트래픽을 커버해야 하며, 앱 필드 암호화(`TRANSPORT_ENCRYPTION`)는 로그인 비밀번호나 bearer 토큰을 보호하지 못하고 HTTPS 대체가 아닙니다.

전달된 클라이언트 IP 헤더는 기본 무시됩니다. 리버스 프록시를 쓴다면 `NOFX_TRUSTED_PROXIES`를 그 정확한 IP/CIDR만으로 설정하고, 프록시가 실제 클라이언트 주소를 덮쓰거나 올바르게 추가하게 하세요. `0.0.0.0/0`, `::/0`, 신뢰 불가 클라이언트를 포함하는 네트워크는 절대 신뢰하지 마세요. 이 설정이 없으면 프록시 뒤 사용자들은 로그인 스로틀을 공유; 인증은 계속 동작합니다. 비밀번호 변경(CLI 리셋 포함)은 기존 세션을 무효화; 이후 재로그인하세요. 로그아웃 폐기는 DB에 저장되고 재시작 후에도 sobrevives.

이 보안 업그레이드는 웹 로그인 한 번을 요구합니다: 고유 세션 ID 없는 오래된 토큰은 거부되어, 메모리의 오래된 로그아웃 레코드가 사라지고 재시작 후 세션이 부활하는 것을 막습니다. 계정, 비밀번호, 거래 기록은 보존됩니다.

</details>

<details>
<summary>Docker 없는 개발</summary>

[go.mod](../../../go.mod)에 지정된 Go 버전, 프론트 Docker 빌드가 쓰는 Node.js 24, TA-Lib를 쓰세요. 프론트 시작 전 차트 서브모듈을 초기화하세요. 환경은 [.env.example](../../../.env.example)로 설정.

```bash
# 백엔드
go build -o nofx .
./nofx

# 프론트, 두 번째 터미널에서
cd web
npm ci
npm run dev
```

</details>

## 모델과 데이터

Frontier와 Autopilot는 NOFX에 설정된 모델을 재사용합니다. [Claw402](https://claw402.ai)는 Base 위 USDC로 정산되는 다중 모델 접근을 제공; Config에서 모델을 고르고 워크스페이스에서 전환하세요.

거래소 가격과 캔들은 선택한 벤주에서 옵니다. AI500과 지원 보유자 분석은 유료 Claw402 경로를 씁니다. 데이터 가용성은 시장과 제공자에 의존: Hyperliquid 보유자 데이터셋은 Binance, OKX, Bitget 데이터의 대체가 아닙니다. 액티비티 스트림은 데이터 읽기와 플랜 진행을 보여줍니다.

AI 수수료, 유료 데이터 수수료, 거래소 거래 자금은 분리됩니다. 거래가 없어도 모델 요청은 과금될 수 있습니다.

## 거래소

Frontier는 현재 Binance, Hyperliquid, OKX, Bitget을 노출합니다. 더 넓은 NOFX 런타임은 Bybit, Gate, KuCoin, Aster, Lighter도 포함합니다. 사용 가능 상품, 주문 유형, 계정 권한은 거래소에 따릅니다.

아래 링크는 개발을 지원하는 파트너 등록 링크입니다. 수수료 제안은 각 거래소가 정합니다.

| 거래소 | 상태 | 파트너 링크 |
| :---- | :----: | :---- |
| <img src="../../../web/public/exchange-icons/binance.jpg" width="20" height="20" style="vertical-align: middle;"/> **Binance** | ✅ | [등록](https://www.binance.com/join?ref=NOFXENG) |
| <img src="../../../web/public/exchange-icons/bybit.png" width="20" height="20" style="vertical-align: middle;"/> **Bybit** | ✅ | [등록](https://partner.bybit.com/b/83856) |
| <img src="../../../web/public/exchange-icons/okx.svg" width="20" height="20" style="vertical-align: middle;"/> **OKX** | ✅ | [등록](https://www.okx.com/join/1865360) |
| <img src="../../../web/public/exchange-icons/hyperliquid.png" width="20" height="20" style="vertical-align: middle;"/> **Hyperliquid** | ✅ | [등록](https://app.hyperliquid.xyz/join/AITRADING) |
| <img src="../../../web/public/exchange-icons/bitget.svg" width="20" height="20" style="vertical-align: middle;"/> **Bitget** | ✅ | [등록](https://www.bitget.com/referral/register?from=referral&clacCode=c8a43172) |
| <img src="../../../web/public/exchange-icons/kucoin.svg" width="20" height="20" style="vertical-align: middle;"/> **KuCoin** | ✅ | [등록](https://www.kucoin.com/r/broker/CXEV7XKK) |
| <img src="../../../web/public/exchange-icons/gate.svg" width="20" height="20" style="vertical-align: middle;"/> **Gate** | ✅ | [등록](https://www.gatenode.xyz/share/VQBGUAxY) |
| <img src="../../../web/public/exchange-icons/aster.svg" width="20" height="20" style="vertical-align: middle;"/> **Aster** | ✅ | [등록](https://www.asterdex.com/en/referral/fdfc0e) |
| <img src="../../../web/public/exchange-icons/lighter.png" width="20" height="20" style="vertical-align: middle;"/> **Lighter** | ✅ | [등록](https://app.lighter.xyz/?referral=68151432) |

## 실행 동작

플랜과 전략 판단은 기존 NOFX 거래소 어댑터를 씁니다. 모델 프롬프트에 지갑 개인 키나 거래소 자격증명은 들어가지 않습니다.

- **검토 가능한 주문.** Frontier는 승인 전 계정, 사이징, 진입, 청산 세부사항을 보여줍니다. Autopilot는 설정된 전략과 런타임 한도를 따릅니다.
- **계정 인식 사이징.** Frontier는 선택 레버리지와 현재 가용 마진을 쓰며 실행 비용을 예약합니다. 수량, 틱 크기, 벤주 한도 여전히 적용.
- **거래소 측 청산.** 런타임은 체결 관측 시 지원 stop-loss/take-profit 주문을 겁니다. 진입과 보호는 원자적이지 않음; 보호 실패 시 거래소 검사.
- **주문 정산.** 불확실 전송 결과는 재전송 대신 거래소와 대조합니다. 미해결 실행은 추가 진입을 멈출 수 있음.
- **로컬 설정.** 거래소 자격증명은 NOFX 서버가 암호화 저장합니다. 설치에는 서명 재료도 있으니 파일과 백업을 보호하세요.

## 아키텍처

```text
데스크톱 브라우저
  Frontier · Config · Dashboard · Strategy
                    │
                NOFX API
                    │
       ┌────────────┴────────────┐
  Frontier 계획           Autopilot
  검토와 승인             전략 루프
       └────────────┬────────────┘
              공유 실행
              거래소 어댑터
                    │
             당신의 거래 계정

모델과 유료 데이터: NOFX 프로바이더 클라이언트 · Claw402
저장: 로컬 설정, 플랜, 실행 기록
```

<details>
<summary이전 인터페이스 워크스루</summary>

이 비디오는 이전 버전 인터페이스를 보여줍니다. 내비게이션과 비주얼 디자인은 이후 변경되었습니다.

https://github.com/user-attachments/assets/3310f495-14c5-4586-a1cc-3d32e44aa505

</details>

## 브랜드 에셋

- [로고 마크 — SVG](../../../web/public/icons/nofx-flow.svg)
- [GitHub 아바타 — PNG, 512 × 512](../../../web/public/brand/nofx-avatar-512.png)
- [GitHub 아바타 — SVG 소스](../../../web/public/brand/nofx-avatar.svg)
- [README 배너 — SVG](../../../docs/assets/nofx-banner.svg)

## 문서

| 가이드 | 내용 |
| :---- | :------- |
| [Frontier](../../../docs/features/trade-planning.md) | 계획, 라이브 실행, 데이터, 복구 |
| [시작하기](../../../docs/getting-started/README.md) | 배포와 거래소 API 가이드 |
| [아키텍처](../../../docs/architecture/README.md) | 시스템 설계와 모듈 색인 |
| [전략 모듈](../../../docs/architecture/STRATEGY_MODULE.md) | 코인 선택, AI 프롬프트, 실행 |
| [FAQ](../../../docs/guides/faq.en.md) | 자주 묻는 질문 |
| [트러블슈팅](../../../docs/guides/TROUBLESHOOTING.md) | 일반 문제 진단 |

## 커뮤니티

[Telegram](https://t.me/nofx_dev_community) · [Twitter/X](https://x.com/vergex_ai) · [Issues](https://github.com/NoFxAiOS/nofx/issues) · [vergex.trade](https://vergex.trade) · [Live dashboard](https://vergex.trade/explore)

## 기여

코드, 문서, 번역, 버그 리포트 모두 환영 — [기여 가이드](../../../CONTRIBUTING.md), [행동 강령](../../../CODE_OF_CONDUCT.md), [보안 정책](../../../SECURITY.md) 참조.

NOFX는 의미 있는 기여를 추적하고 생태계가 자라면 보상할 intends합니다. 우선 이슈는 더 높은 가중치.

| 기여 | 가중치 |
| :---- | :----: |
| 고정 이슈 PR | ★★★★★★ |
| 코드 (머지 PR) | ★★★★★ |
| 버그 수정 | ★★★★ |
| 기능 아이디어 | ★★★ |
| 버그 리포트 | ★★ |
| 문서 | ★★ |

<a href="https://github.com/NoFxAiOS/nofx/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=NoFxAiOS/nofx" alt="Contributors"/>
</a>

## 스폰서

<a href="https://github.com/pjl914335852-ux"><img src="https://github.com/pjl914335852-ux.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cat9999aaa"><img src="https://github.com/cat9999aaa.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/1733055465"><img src="https://github.com/1733055465.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/kolal2020"><img src="https://github.com/kolal2020.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/CyberFFarm"><img src="https://github.com/CyberFFarm.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/vip3001003"><img src="https://github.com/vip3001003.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/mrtluh"><img src="https://github.com/mrtluh.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/cpcp1117-source"><img src="https://github.com/cpcp1117-source.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/match-007"><img src="https://github.com/match-007.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/leiwuhen1715"><img src="https://github.com/leiwuhen1715.png" width="50" height="50" style="border-radius:50%"/></a>
<a href="https://github.com/SHAOXIA1991"><img src="https://github.com/SHAOXIA1991.png" width="50" height="50" style="border-radius:50%"/></a>

[스폰서가 되세요](https://github.com/sponsors/NoFxAiOS)

<br/>

NOFX가 유용하다면, 별 하나가 다른 트레이더가 찾게 돕습니다.

[![Star History Chart](https://star-history.dera.page/svg?repos=NoFxAiOS/nofx&type=Date)](https://star-history.dera.page/#NoFxAiOS/nofx&Date)

## 라이선스

[AGPL-3.0](../../../LICENSE)

<sub>자동 트레이딩은 상당한 위험을 수반합니다. AI 기반 전략은 실험적이며 돈을 잃을 수 있습니다. 포지션을 적정 규모로, 각 벤주를 이해하고, 잃어도 되는 자금만 거래하세요. 전체 [면책](../../../DISCLAIMER.md).</sub>