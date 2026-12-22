# Copyright 2023 Aalyria Technologies, Inc., and its affiliates.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Build rules for the Go CDPI agent. These shouldn't depend on any other
# internal packages apart from those found in //api.

load("@rules_go//go:def.bzl", "go_library", "go_test")
load("@rules_shell//shell:sh_test.bzl", "sh_test")

go_library(
    name = "nbictl",
    srcs = [
        "config.go",
        "connection.go",
        "fs.go",
        "generate_auth_token.go",
        "generate_rsa_key.go",
        "grpcurl.go",
        "login.go",
        "model.go",
        "model_upsert_scenario.go",
        "nbictl.go",
        "progress.go",
        "progress_style.go",
        "provisioning.go",
        "retry.go",
        "serviceaccount.go",
        "solution.go",
        "status.go",
    ],
    importpath = "aalyria.com/spacetime/tools/nbictl",
    visibility = ["//visibility:public"],
    x_defs = {
        # Resolved by stamped link actions from the volatile SPACETIME_VERSION
        # workspace-status key (bazel/tools/get_workspace_status.sh) so the
        # binary's bytes stay identical across commits that don't change its
        # inputs; unstamped builds keep the source default.
        "Version": "{SPACETIME_VERSION}",
    },
    deps = [
        "//api/audit/v1alpha:audit_go_grpc",
        "//api/federation/interconnect/v1alpha:interconnect_go_proto",
        "//api/model/v1:v1_go_proto",
        "//api/permissions/v1alpha:permissions_go_grpc",
        "//api/provisioning/v1alpha:provisioning_go_grpc",
        "//api/scheduling/v1alpha:scheduling_go_grpc",
        "//api/solution/v1alpha:solution_go_proto",
        "//api/status/v1:status_go_grpc",
        "//api/telemetry/v1alpha:telemetry_go_grpc",
        "//auth",
        "//common/quictransport",
        "//tools/devicelogin",
        "//tools/nbictl/proto:nbictl_go_proto",
        "//tools/nbictl/proto:omni_fragment_go_proto",
        "//tools/nbictl/proto:provisioning_go_proto",
        "//tools/tokenfile",
        "@com_github_cenkalti_backoff_v7//:backoff",
        "@com_github_deckarep_golang_set_v3//:golang-set",
        "@com_github_fullstorydev_grpcurl//:grpcurl",
        "@com_github_google_uuid//:uuid",
        "@com_github_gosuri_uiprogress//:uiprogress",
        "@com_github_jhump_protoreflect_v2//grpcreflect",
        "@com_github_jhump_protoreflect_v2//protoresolve",
        "@com_github_jonboulle_clockwork//:clockwork",
        "@com_github_mattn_go_isatty//:go-isatty",
        "@com_github_samber_lo//:lo",
        "@com_github_sourcegraph_conc//pool",
        "@com_github_urfave_cli_v2//:cli",
        "@org_golang_google_genproto//googleapis/type/interval",
        "@org_golang_google_grpc//:grpc",
        "@org_golang_google_grpc//codes",
        "@org_golang_google_grpc//credentials",
        "@org_golang_google_grpc//credentials/insecure",
        "@org_golang_google_grpc//encoding/gzip",
        "@org_golang_google_grpc//keepalive",
        "@org_golang_google_grpc//status",
        "@org_golang_google_protobuf//encoding/protojson",
        "@org_golang_google_protobuf//encoding/prototext",
        "@org_golang_google_protobuf//encoding/protowire",
        "@org_golang_google_protobuf//proto",
        "@org_golang_google_protobuf//reflect/protodesc",
        "@org_golang_google_protobuf//reflect/protoreflect",
        "@org_golang_google_protobuf//types/descriptorpb",
        "@org_golang_google_protobuf//types/known/timestamppb",
        "@org_golang_x_sync//errgroup",
        "@org_golang_x_sync//semaphore",
        "@org_golang_x_text//message",
        "@org_outernetcouncil_nmts//v1/lib/entityrelationship",
        "@org_outernetcouncil_nmts//v1/lib/graph",
        "@org_outernetcouncil_nmts//v1/lib/validation",
        "@org_outernetcouncil_nmts//v1/proto:nmts_go_proto",
    ],
)

go_test(
    name = "nbictl_test",
    srcs = [
        "config_test.go",
        "connection_test.go",
        "fake_model_store_test.go",
        "fake_modelapi_server_test.go",
        "fake_provisioning_server_test.go",
        "fake_statusapi_server_test.go",
        "generate_auth_token_test.go",
        "generate_rsa_key_test.go",
        "grpcurl_test.go",
        "login_test.go",
        "model_benchmark_test.go",
        "model_paging_test.go",
        "model_sync_test.go",
        "model_test.go",
        "model_upsert_fragment_test.go",
        "model_upsert_scenario_test.go",
        "omni_fragment_test.go",
        "progress_style_test.go",
        "progress_test.go",
        "provisioning_sync_test.go",
        "retry_test.go",
        "serviceaccount_test.go",
        "status_test.go",
    ],
    embed = [":nbictl"],
    deps = [
        "//api/model/v1:v1_go_proto",
        "//api/provisioning/v1alpha:provisioning_go_grpc",
        "//api/status/v1:status_go_grpc",
        "//auth",
        "//tools/nbictl/proto:nbictl_go_proto",
        "//tools/nbictl/proto:omni_fragment_go_proto",
        "@com_github_golang_jwt_jwt_v5//:jwt",
        "@com_github_google_go_cmp//cmp",
        "@com_github_urfave_cli_v2//:cli",
        "@org_golang_google_grpc//:grpc",
        "@org_golang_google_grpc//codes",
        "@org_golang_google_grpc//credentials",
        "@org_golang_google_grpc//metadata",
        "@org_golang_google_grpc//reflection",
        "@org_golang_google_grpc//status",
        "@org_golang_google_protobuf//encoding/protojson",
        "@org_golang_google_protobuf//encoding/prototext",
        "@org_golang_google_protobuf//proto",
        "@org_golang_google_protobuf//testing/protocmp",
        "@org_golang_google_protobuf//types/known/emptypb",
        "@org_golang_x_sync//errgroup",
        "@org_outernetcouncil_nmts//v1/lib/entityrelationship",
        "@org_outernetcouncil_nmts//v1/lib/validation",
        "@org_outernetcouncil_nmts//v1/proto:nmts_go_proto",
        "@org_outernetcouncil_nmts//v1/proto/ek/physical:physical_go_proto",
        "@rules_go//go/tools/bazel",
    ],
)

# Check that the README.md file matches the output of the nbictl tool's
# "readme" subcommand exactly. Normally the README file would be a `genfile`
# rule, but for ease of browsing documentation we want it to be checked in.
sh_test(
    name = "readme_test",
    size = "small",
    srcs = ["readme_test.sh"],
    data = [
        ":README.md",
        "//tools/nbictl/cmd/nbictl",
    ],
)

# Benchmarks-only sibling of :nbictl_test, routed to the Pool=bench Buildbarn
# executors and published to the benchmark database. Written out longhand, not via
# //bazel/bench:defs.bzl because this package is copybara-exported to
# github.com/aalyria/api (tools/oss/github_api/copy.bara.sky) and bazel/bench
# is not; a load() of it would leave an unresolvable label in the exported
# workspace, whose CI runs a full `bazel test //...`. Keep in sync with
# bazel/bench/defs.bzl. Gazelle manages go_test rules by name and only
# generates ":nbictl_test", so it leaves this target alone -- but it also never
# updates these deps. Keep them in sync with :nbictl_test above.
go_test(
    name = "nbictl_bench",
    timeout = "eternal",
    srcs = [
        "config_test.go",
        "connection_test.go",
        "fake_model_store_test.go",
        "fake_modelapi_server_test.go",
        "fake_statusapi_server_test.go",
        "generate_auth_token_test.go",
        "generate_rsa_key_test.go",
        "grpcurl_test.go",
        "login_test.go",
        "model_benchmark_test.go",
        "model_sync_test.go",
        "model_test.go",
        "omni_fragment_test.go",
        "progress_test.go",
        "serviceaccount_test.go",
        "status_test.go",
    ],
    args = [
        "-test.bench=.",
        "-test.run=^$$",
        "-test.benchtime=2s",
        "-test.count=1",
        "-test.benchmem",
    ],
    embed = [":nbictl"],
    exec_properties = {"test.Pool": "bench"},
    msan = "off",
    race = "off",
    tags = [
        "bench",
        "manual",
        "no-cache",
        "no_ci_pipeline",
    ],
    deps = [
        "//api/model/v1:v1_go_proto",
        "//api/status/v1:status_go_grpc",
        "//auth",
        "//tools/nbictl/proto:nbictl_go_proto",
        "//tools/nbictl/proto:omni_fragment_go_proto",
        "@com_github_golang_jwt_jwt_v5//:jwt",
        "@com_github_google_go_cmp//cmp",
        "@com_github_urfave_cli_v2//:cli",
        "@org_golang_google_grpc//:grpc",
        "@org_golang_google_grpc//codes",
        "@org_golang_google_grpc//credentials",
        "@org_golang_google_grpc//metadata",
        "@org_golang_google_grpc//reflection",
        "@org_golang_google_grpc//status",
        "@org_golang_google_protobuf//encoding/prototext",
        "@org_golang_google_protobuf//proto",
        "@org_golang_google_protobuf//testing/protocmp",
        "@org_golang_google_protobuf//types/known/emptypb",
        "@org_golang_x_sync//errgroup",
        "@org_outernetcouncil_nmts//v1/lib/validation",
        "@org_outernetcouncil_nmts//v1/proto:nmts_go_proto",
        "@org_outernetcouncil_nmts//v1/proto/ek/physical:physical_go_proto",
        "@rules_go//go/tools/bazel",
    ],
)
