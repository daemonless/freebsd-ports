PORTNAME=	podman
DISTVERSIONPREFIX=	v
DISTVERSION=	6.2.1
CATEGORIES=	sysutils
PKGNAMESUFFIX=	6

MAINTAINER=	ahze@FreeBSD.org
COMMENT=	Manage Pods, Containers and Container Images (6.x branch)
WWW=		https://podman.io/

LICENSE=	APACHE20
LICENSE_FILE=	${WRKSRC}/LICENSE

BUILD_DEPENDS=	bash:shells/bash \
		ggrep:textproc/gnugrep \
		go-md2man:textproc/go-md2man \
		gsed:textproc/gsed
LIB_DEPENDS=	libgpgme.so:security/gpgme
RUN_DEPENDS=	aardvark-dns:dns/aardvark-dns \
		conmon:sysutils/conmon \
		container-libs-common>=0:sysutils/containers-common \
		${LOCALBASE}/libexec/podman/netavark:net/netavark \
		ocijail:sysutils/ocijail

USES=		cpe gmake go:no_targets pkgconfig python:build shebangfix
CPE_VENDOR=	podman_project
USE_GITHUB=	yes
GH_ACCOUNT=	podman-container-tools
USE_RC_SUBR=	podman podman_service

SHEBANG_FILES=	${WRKSRC}/hack/markdown-preprocess
MAKE_ARGS=	SHELL=${LOCALBASE}/bin/bash
MAKE_ENV+=	GOTOOLCHAIN=local
INSTALL_TARGET=	install install.completions

CONFLICTS_INSTALL=	podman

post-install:
	${STRIP_CMD} ${STAGEDIR}${PREFIX}/bin/podman \
		${STAGEDIR}${PREFIX}/bin/podman-remote

.include <bsd.port.mk>
