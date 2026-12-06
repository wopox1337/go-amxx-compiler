package pawnlint

import "github.com/wopox1337/go-amxx-compiler/internal/stockamxx"

// stock1105490 is the transitive <amxmodx>, <fakemeta>, and <hamsandwich> include closure from the
// upstream AMXX edfa842d75d261bce362d40642a8c9731f75529e src snapshot.
// The official 1.10.0.5490 bundle generates different version.inc bytes;
// its exact digest is also listed. Names alone are never treated as proof.
var stock1105490 = map[string][]string{
	"amxconst.inc":        {"c5e8f5bf4155a7a2b1c7060bc6cb28bba547d5e1d48c23b70268e9fdde039ee8"},
	"amxmodx.inc":         {"62e8fd16d3ae8ca14ea7e273aecfe5646d39b47789c3a2a17fb1a10d6e00ec12"},
	"amxmodx_version.inc": {"6ad8a9e8c002ad8ec3dbff9585d16a91dbee3e73b4959d90bf13e58c5004c2d9", "0248742780367c2537d0505657c25d882db709795058247b6c3e313ddd35a3aa", stockamxx.PlaygroundVersionSHA256},
	"cellarray.inc":       {"a05c600d5f89272c95a9fdaaba8cf5e182790f167a9243d2a79365550fe06a5d"},
	"cellstack.inc":       {"341f98bf5ad28509ed4c8d853613c647443c8cb6a92d55170025b4289e40c280"},
	"celltrie.inc":        {"7668ceced46f4b9a906c1037724f03bd3d0bbfe6bf2a94bfc55d71a130d712f4"},
	"core.inc":            {"ac963113aa81c701c9c6a704400ac23fb1b8177140bb08401a3e1a2459fa5dd8"},
	"cstrike_const.inc":   {"b6e23f4a90af4de39ff146c919c64b086f00858432f2b2757887f2fb04296024"},
	"cvars.inc":           {"14e7698bb08f4457b898d6fe117c1722a3dcdb17a53d926156ab92ed2d724e29"},
	"datapack.inc":        {"f09770ba55f18c0c0977b9a87664c061f710d06f77a503007eca5c04a3f3b934"},
	"fakemeta.inc":        {"61bed06364e0ef06f1bcf210d229b827f27c416fb250c0d52a148736c20e1a5c"},
	"fakemeta_const.inc":  {"00196dbf08e736cbd2a54660f7f809256476c10dee165ff4d9b378b0dca7cd57"},
	"file.inc":            {"89585795aa9f99181ef84fadca3937a6bfd10aeae1043c14e5de03a86f7cba14"},
	"float.inc":           {"569865729f8c0f8df48e58623c3860379214c1c2c539e330567bbded5f634675"},
	"gameconfig.inc":      {"fc7af8c1fee647fbe0c8e9ff4832ccccac463ab3ea0c74ff1ca01af972b2d7f1"},
	"ham_const.inc":       {"1155117ebcb48522614879407ae11dea6b66f5973dfc379127bcb052e2092971"},
	"hamsandwich.inc":     {"5724d2bcec8e9e5924eb293cdae394cf3d819680e2a26b3b03139183315289c6"},
	"hlsdk_const.inc":     {"d1687aadec6fc065f660cbd48ada48e5059332c47fb74cc18b5a1294640aaba3"},
	"lang.inc":            {"809be93b0179d8703d68275dcba2da72fa64a414ac38de2c3e98f0b44479eb77"},
	"message_const.inc":   {"0dc7d34c89f84bc8056f749729774c6707695d0bfbc32c1a4cd8c8f4d983afbc"},
	"message_stocks.inc":  {"eb5979cd4419e3403b77ab73cf3d712efa379dba038d9e5744a5491b10fff11f"},
	"messages.inc":        {"0b721e89ed94e80c537ca48988b3aff3b36b2e2caffa77fa42c29e9df16055ed"},
	"newmenus.inc":        {"3f16685b076d95991cc8fe3fcffef671638010063da144365f8f94def52e1055"},
	"sorting.inc":         {"f030547b2f9ad3eeb8319e7b990d3ca3299866d2ceeeb18994113137efce7cbb"},
	"string.inc":          {"e3c0fea7e84f7b6abcb4e669446b5476014dc5c37c9b443b5e07f6bae242ff53"},
	"string_const.inc":    {"5726ed185ce7c64946aacd9b68377061ecbefbe846152919bf1f945622e79683"},
	"string_stocks.inc":   {"28798d8551c5f7f284a2b525462d2ac26e19f211b0145fd914ffcc9da13d0e70"},
	"textparse_ini.inc":   {"6c718caeb84193f58a2d3d703bfcc4ef32a94b58248b5957eb9f2a0736987ba1"},
	"textparse_smc.inc":   {"df7d724508480e5938d9027f4e89c44e0c0a01a6b7c58a2cb850ba9d4c1697c2"},
	"vault.inc":           {"8e8d383e3cd34c6c80084d73545a2fb6bce708668ae8a7740fb5a7466ae05eac"},
	"vector.inc":          {"3c47a0e251cf80dbece2fa4a4a857fbc1d73c4c57df92aa703d6f911caffcec9"},
}
