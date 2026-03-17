package regexp_utils_test

import (
	"regexp"
	"testing"

	"github.com/jae2274/careerhub-posting-skillscanner/careerhub/posting_service/skillscanner/regexp_utils"
	"github.com/stretchr/testify/require"
)

func TestInitializeOnlyWordRegex(t *testing.T) {

	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("kotlin"), "javascript, typescript 개발 경험", false)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("java"), "javascript, typescript 개발 경험", false)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("springboot"), "spring boot api 개발 경험", false)

	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("javascript"), "node.js,JAVAscript,typescript 개발 경험", true)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("spring boot"), "springboot api 개발 경험", true)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("typescript"), "node.js,javascript,TYPESCRIPT 개발 경험", true)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("java"), "node.js,javascript,TYPESCRIPT 개발 경험", false)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("script"), "node.js,javascripts,TYPESCRIPT 개발 경험", false)

	// C++의 + 같은 특수문자는 유의하여 \\+로 대체하도록 한다.
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("C++"), "C++개발 경험", true)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("C++"), "C/C++개발 경험", true)

	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("C"), "C++ 개발 경험", false)
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("C"), "C# 개발 경험", false)

	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("C#"), "C#개발 경험", true)

	//대소문자 구분없이 매칭된다.
	assertContainsMatchIn(t, regexp_utils.InitializeOnlyWordRegex("kubernetes"), `•Kubernetes 클러스터를 구성하고 운영하며, 컨테이너화된 애플리케이션 배포 및 최적화
• Kubernetes Operator 및 CRD(Custom Resource Definition) 개발 및 운영
• API 및 내부 서비스 개발 및 유지보수 (Python, Go 등 활용)
• ETL(Workflow) 관련 프로세스 개발 및 운영
• CI/CD 파이프라인 설계 및 구현하여 자동화된 빌드, 테스트 및 배포 프로세스 운영
• 모니터링, 로깅 및 알림 시스템을 통해 시스템 성능 및 안정성 지속 개선
• 기술적 문제 해결 및 효율적인 해결책 제공을 위한 지원`, true)
}

func TestInitializePrefixRegex(t *testing.T) {
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("java"), "javascript", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("java"), "java", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("java"), "JAVASCRIPT", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("java"), "JAVA", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("JAVA"), "javascript", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("JAVA"), "java", true)

	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("spring boot"), "spring boot", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("spring boot"), "springboot", true)
	assertContainsMatchIn(t, regexp_utils.InitializePrefixRegex("springboot"), "spring boot", false)
}

func assertContainsMatchIn(t *testing.T, regexpString string, text string, expected bool) {
	isContainsMatchIn := regexp.MustCompile(regexpString).MatchString(text)

	require.Equal(t, expected, isContainsMatchIn)
}
