# Controller source and license notices

- The Controller includes adaptations from [MHSanaei/3x-ui](https://github.com/MHSanaei/3x-ui/tree/2730e4d071ae7d05225d44930463fccfa89b630e), including the web sidebar, mobile drawer, node list, and form layout. See the GPL-3.0 license in `LICENSE.3x-ui` and the attribution in the corresponding XUI source.
- The Controller embeds [bin456789/reinstall](https://github.com/bin456789/reinstall/tree/5c697ad66f686ced595a556bfc0691732e7db4fa) files under GPL-3.0. The exact files, local changes, and license are in `internal/controller/dd/assets/` in the corresponding XUI source.
- The Controller includes the unmodified Xray-core binary for proxy checks under MPL-2.0. See `LICENSE.Xray-core`. Use the Xray `proxy_client` entry in the accompanying `versions.json` for the official release and corresponding source commit. Source files adapted from Xray-core retain their notices in the XUI source.
- The Controller package includes unmodified official sing-box musl binaries under GPL-3.0-or-later for Draft validation. See `LICENSE.sing-box`. The sing-box `config_checker` entry lists 1.14.4 at `usr/local/lib/xui/sing-box` and 1.14.5 at `usr/local/lib/xui/sing-box-1.14.5`. The corresponding releases, source commits and digests are in the same `versions.json` catalogue.

The fixed release provides the corresponding XUI source archive alongside the installation package. The archive contains the Go and Web source, dependency manifests, build scripts, and installation scripts for that version. The release notes identify its commit and SHA256.
