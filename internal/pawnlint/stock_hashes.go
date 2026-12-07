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

// ReAPI 5.29.0.358 at 1c448d06e8c1cebaea061d6b81b94e85f6262649,
// with reapi_version.inc from that release's binary asset. These exact
// bytes match the Playground package and no workspace substitute is trusted.
var compatiblePackageHeaders = map[string][]string{
	"cssdk_const.inc":         {"88bfe602a7c01414436f49c8e38e6b6d82dea62fd398c4e9ba9bde94eedf3041"},
	"reapi.inc":               {"b704a522cf4fef7d1d2885c453f541d40dcb11b34d40c8847a72dbe5712379f1"},
	"reapi_engine.inc":        {"193238175a53206928d8b60d3c36c85bf82f3e09fcae1a564284cbc22a48f610"},
	"reapi_engine_const.inc":  {"5e5350230d96823153113dfb35ffdbcfbe7065561f56396b6a6cd5f940c0332d"},
	"reapi_gamedll.inc":       {"aba4fd8ffb97d040354b4a3d6e0c2f76a09e418aa4fe743775e080405568aed5"},
	"reapi_gamedll_const.inc": {"94db9c8c32799e05e43c07eb92434e42db7450e6a3ff1ccc363e77fbb552ab66"},
	"reapi_rechecker.inc":     {"5936efcaa1e80d69235ba942bd357ec60cba2ee460886a665fda84224eb8c177"},
	"reapi_reunion.inc":       {"0622b6a0365e33c4399dba6d90791748c6e8a6c11be61fc7794fc3de582b15d2"},
	"reapi_version.inc":       {"00668810544393a942391b93cf0e42c7987b2edac97743304b020f3c701780c1"},
	"reapi_vtc.inc":           {"ff03d8612961065584745004bd0ba570669ebcf4139c8ac4a58f6010739f71a3"},
	// amxxeasyhttp 1.5.0 at 06bc647b2a8897280ce87891d114c4111d85e034.
	"easy_http.inc":      {"31b2e852ceaa2012bdfc8725f8dad41cbf0b67a271c7c97ea60c130807af9bdd"},
	"easy_http_json.inc": {"9b804efd85b2d2b1bc9fa125e0de4789db84bcdd1f964ebb2f2faec8ed4f831d"},
	// addtofullpack-manager 1.1.0 at c83d11d80fccc137c49faed7dee7747e6f16e103.
	"addtofullpack_manager.inc": {"6259fe32a287fe773e1d45d6486f1e89ee74dc7c7b5031ca4db4085e4c40e3ef"},
	// weaponmod 2025-10-05 at ec67f02d3353d6bf5a41eedcec1033aa7af308d6.
	"hl_wpnmod.inc":        {"c2ae722e7671461e2e33c2b17a7798258ee953c7439f3deae569122193fb7c96"},
	"hl_wpnmod_compat.inc": {"ef69ccbf490681c5a6e43adad86f43c17b669346a28b3739bbc9ce0d435633d6"},
	"hl_wpnmod_const.inc":  {"7d849400881b01f5925c6a95e306d4ea937a3f0e65f73a7e5fe478d574e3aa61"},
	// environmentvariables 0.0.2 at 6acc8a82782acdb901ee1a09fa6b39de0688dafa.
	"EnvironmentVariables.inc": {"970d9eac02d727959c9760230719decf9a7d97c52ddef19b3128df8d1e45056d"},
}
