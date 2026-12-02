# Files written by Trados Studio, TagEditor, MultiTerm, memoQ, Phrase and Wordfast

The tests in `internal/realworld` read these files, write a translation into
every segment that can take one, and read the result again; memories are
read and imported. The files were
written by the tools themselves, not by Interlinea, and come from public
repositories whose licences allow them to be copied. Each file is unchanged;
only its name is new.

| File | Written by | Source | Licence |
|---|---|---|---|
| `trados/disfr-change-tracking.sdlxliff` | Trados Studio, with tracked changes | [AlissaSabre/disfr](https://github.com/AlissaSabre/disfr) `UnitTestDisfrDoc/Samples/ChangeTracking_Trados_1.sdlxliff` | BSD, `licenses/disfr.txt` |
| `trados/disfr-spelling-checker.doc.sdlxliff` | Trados Studio, from Word | disfr `Configuring_Spelling_Checker.doc.sdlxliff` | BSD |
| `trados/disfr-language-support.doc.sdlxliff` | Trados Studio, from Word | disfr `Language_Support.doc.sdlxliff` | BSD |
| `trados/disfr-new-features.ppt.sdlxliff` | Trados Studio, from PowerPoint | disfr `New_features.ppt.sdlxliff` | BSD |
| `trados/rws-quotes.docx.sdlxliff` | Trados Studio, locked and signed-off segments | [RWS/Sdl-Community](https://github.com/RWS/Sdl-Community) `XLIFF Manager for Trados Studio/XLIFF.Manager.UnitTests/TestFiles/Sdlxliff/QuotesSample.docx.sdlxliff` | Apache 2.0, `licenses/rws-sdl-community.txt` |
| `trados/rws-tts.docx.sdlxliff` | Trados Studio, untranslated | RWS/Sdl-Community `SDLTM Import Plus/SDLTMImportUnitTests/TestingFiles/TTSExample.docx.sdlxliff` | Apache 2.0 |
| `trados/rws-quickplace.docx.sdlxliff` | Trados Studio | RWS/Sdl-Community `SDLTM Import Plus/SDLTMImportUnitTests/TestingFiles/#1 - quickplace.docx.sdlxliff` | Apache 2.0 |
| `trados/rws-photo-printer.doc.sdlxliff` | Trados Studio, one memory match | [RWS/trados-studio-api-samples](https://github.com/RWS/trados-studio-api-samples) `LanguagePlatform/TMAutomation/SamplePhotoPrinter.doc.sdlxliff` | Apache 2.0, `licenses/rws-trados-studio-api-samples.txt` |
| `trados/rws-perfect-match.docx.sdlxliff` | Trados Studio | [RWS/Sdl-studio-powershell-toolkit](https://github.com/RWS/Sdl-studio-powershell-toolkit) `Samples/ForPerfectMatch/de-DE/Translatable/sample1_word.docx.sdlxliff` | Apache 2.0, `licenses/rws-sdl-studio-powershell-toolkit.txt` |
| `trados/rws-sample.sdltb` | MultiTerm | RWS/trados-studio-api-samples `ProjectAutomation/Sdl.SDK.ProjectAutomation.Samples.Examples/SampleFiles/Sample.sdltb` | Apache 2.0 |
| `trados/rws-printer.sdltb` | MultiTerm | RWS/trados-studio-api-samples `.../SampleFiles/Termbase/Software.sdltb` | Apache 2.0 |
| `trados/sdltm-importer-fr-en.sdltm` | Trados Studio, a memory with tags | [diasks2/sdltm_importer](https://github.com/diasks2/sdltm_importer) `spec/sample_test_files/sample.sdltm` | MIT, `licenses/sdltm-importer.txt` |
| `trados/sdltm-importer-es-de.sdltm` | Trados Studio, a memory | sdltm_importer `spec/sample_test_files/sample_2.sdltm` | MIT |
| `trados/disfr-tea-party.sdltm` | Trados Studio, a memory | disfr `UnitTestDisfrDoc/Samples/tea-party.sdltm` | BSD |
| `trados/rws-general-en-de.sdltm` | Trados Studio, a memory with a list field | RWS/trados-studio-api-samples `.../SampleFiles/General En-De.sdltm` | Apache 2.0 |
| `wordfast/txt-tm-importer-pt-en.txt` | Wordfast, a memory in UTF-16 | [diasks2/txt_tm_importer](https://github.com/diasks2/txt_tm_importer) `spec/sample_files/wordfast_1.txt` | MIT, `licenses/txt-tm-importer.txt` |
| `wordfast/txt-tm-importer-en-es.txt` | Wordfast, a memory of a later version | txt_tm_importer `spec/sample_files/wordfast_2.txt` | MIT |
| `phrase/xlfql-ja-en.mxliff` | Phrase, from Word, with codes | [capybara-translation/xlfql](https://github.com/capybara-translation/xlfql) `data/sample.mxliff` | MIT, `licenses/xlfql.txt` |
| `wordfast/okapi-test01.docx.txml` | Wordfast Pro, from Word | the Okapi Framework's test files, as kept in [patois-labs/bilingua](https://github.com/patois-labs/bilingua) `bilingua-wordfast/tests/data/Test01.docx.txml` | Apache 2.0, `licenses/okapi-via-bilingua-apache-2.0.txt` |
| `wordfast/okapi-test02.html.txml` | Wordfast Pro, from HTML | Okapi, bilingua `bilingua-wordfast/tests/data/Test02.html.txml` | Apache 2.0 |
| `wordfast/okapi-test03.mif.txml` | Wordfast Pro, from FrameMaker | Okapi, bilingua `bilingua-wordfast/tests/data/Test03.mif.txml` | Apache 2.0 |
| `tageditor/okapi-test01.html.ttx` | TagEditor 8.2, from HTML | Okapi, bilingua `bilingua-ttx/tests/data/okapi_test01.ttx` | Apache 2.0 |
| `tageditor/okapi-test02-segmented.html.ttx` | TagEditor 8.2, segmented | Okapi, bilingua `bilingua-ttx/tests/data/okapi_test02_allseg.ttx` | Apache 2.0 |
| `tageditor/okapi-test02-unsegmented.html.ttx` | TagEditor 8.2, the same document never segmented | Okapi, bilingua `bilingua-ttx/tests/data/okapi_test02_noseg.ttx` | Apache 2.0 |
| `tageditor/okapi-issue-164.doc.ttx` | TagEditor 8.3, from Word, never segmented | Okapi, bilingua `bilingua-ttx/tests/data/okapi_issue_164.ttx` | Apache 2.0 |
| `memoq/disfr-change-tracking.mqxliff` | memoQ, with tracked changes | disfr `ChangeTracking_memoQ_1.mqxliff` | BSD |
| `memoq/disfr-git.html.mqxlz` | memoQ, archive of an HTML document | disfr `git.html_jpn.mqxlz` | BSD |
| `trados/filkin-bees.txt.sdlxliff` | Trados Studio 2024, made in 2025 | [paulfilkin/Python-scripts](https://github.com/paulfilkin/Python-scripts) `AI_QE/fr-FR/bees_EN .txt.sdlxliff` | public domain (Unlicense), `licenses/filkin-python-scripts.txt` |
| `trados/filkin-dogs.txt.sdlxliff` | Trados Studio 2024, made in 2025 | paulfilkin/Python-scripts `AI_QE (all LLM)/Sample Files For Testing/es-ES/dogs_EN .txt.sdlxliff` | Unlicense |
| `trados/portage-unknown-segments.sdlxliff` | Trados Studio, with Word's non-breaking and optional hyphens as `&#x1E;` and `&#x1F;` | [nrc-cnrc/Portage-SMT-TAS](https://github.com/nrc-cnrc/Portage-SMT-TAS) `test-suite/data/sdlxliff/UnknownSegments_en-CA_fr-CA.v5.sdlxliff` | MIT, `licenses/portage.txt` |
| `trados/groupsharekit-2015.sdlppx` | Trados Studio 2015, a project package with backslashes in its entry names | [RWS/groupsharekit.net](https://github.com/RWS/groupsharekit.net) `Sdl.Community.GroupShareKit.Tests.Integration/Resources/ProjectPackage.sdlppx` | MIT, `licenses/groupsharekit.txt` |
| `trados/groupsharekit-2022.sdlppx` | Trados Studio 2022, a project package with two target languages | RWS/groupsharekit.net `.../Resources/ProjectPackage_1.sdlppx` | MIT |
| `trados/okapi-ts2017.sdlppx` | Trados Studio 2017, a project package | the Okapi Framework's test files, as mirrored in [d1c0n/Okapi](https://github.com/d1c0n/Okapi) `okapi/filters/sdlpackage/src/test/resources/ts2017-test01.sdlppx` | Apache 2.0, `licenses/okapi.txt` |
| `trados/okapi-test-packages.sdlppx` | Trados Studio 2021, a project package with folders and a custom language | Okapi `.../resources/test-packages.sdlppx` | Apache 2.0 |
| `trados/okapi-test-packages.sdlrpx` | Trados Studio 2021, the return package of the one above | Okapi `.../resources/test-packages.sdlrpx` | Apache 2.0 |
| `memoq/bbio-locked.mqxliff` | memoQ 10.3, with a locked segment | [bb-io/OpenAI](https://github.com/bb-io/OpenAI) `Tests.OpenAI/Input/locked.mqxliff` | MIT, `licenses/bbio-openai.txt` |
| `memoq/tm2tb-en-es.mqxliff` | memoQ 10.4 | [luismond/tm2tb](https://github.com/luismond/tm2tb) `tests/data/test_bitext_en_es.mqxliff` | GPL 3.0, `licenses/tm2tb.txt` |
| `memoq/trans-aio.mqxliff` | memoQ 11.2 | [sbkocoglu/trans-aio](https://github.com/sbkocoglu/trans-aio) `tests/test_document.mqxliff` | AGPL 3.0, `licenses/trans-aio.txt` |
| `memoq/mt-quality-review-mt.mqxliff` | memoQ 11.6, machine translation | [ikuehirata/MT-quality-review](https://github.com/ikuehirata/MT-quality-review) `sample_and_materials/mt.mqxliff` | MIT, `licenses/mt-quality-review.txt` |
| `memoq/mqxliff-viewer-status.xlsx.mqxliff` | memoQ 11.6, from Excel, segments in several states | [ikuehirata/mqxliff-viewer](https://github.com/ikuehirata/mqxliff-viewer) `sample/translation_status_sample.xlsx_jpn.mqxliff` | MIT, `licenses/mqxliff-viewer.txt` |
| `memoq/xliffkit-ph.mqxliff` | memoQ | [ikuehirata/xliffkit](https://github.com/ikuehirata/xliffkit) `examples/01_fix_ph_to_bpt_ept/input.mqxliff` | MIT, `licenses/xliffkit.txt` |
| `memoq/xliffkit-split.mqxliff` | memoQ | xliffkit `examples/02_split/output.mqxliff` | MIT |
| `memoq/xliffkit-translated.mqxliff` | memoQ, translated | xliffkit `examples/03_merge/input.mqxliff` | MIT |

The repositories were read at these commits: disfr `7f47558`, xliffkit
`a1db2b7`, trados-studio-api-samples `4cf88a2`, Sdl-Community `70229c4`,
Sdl-studio-powershell-toolkit `4f45d9a`, sdltm_importer `8b2df47`,
txt_tm_importer `f6b8fd9`, xlfql `119f1d6`, bilingua `e5e0e5d`.

The later ones were read at these commits: d1c0n/Okapi `95cfd50`,
groupsharekit.net `22e798d`, Python-scripts `e5b4593`, Portage-SMT-TAS
`73f5a65`, bb-io/OpenAI `2436609`, MT-quality-review `0fc8e5a`,
mqxliff-viewer `616d3af`, trans-aio `ec1617a`, tm2tb `d368036`.

No memoQ handoff (.mqout) or delivery (.mqback) package made by memoQ
could be found under a licence that allows copying it, and no return
package of Interlinea's has been opened in Trados or memoQ themselves.
