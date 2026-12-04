using Test
using Jacquard
using JSON

fixtures = get(ENV, "JACQUARD_FIXTURES", isdir(joinpath(@__DIR__, "fixtures")) ? joinpath(@__DIR__, "fixtures") : normpath(joinpath(@__DIR__, "../../../test/fixtures")))

@testset "Installed package" begin
    request = raw"""{"document":{"document_id":"smoke","language":"en","text":"Three volunteers attended."},"extraction":{"participants":{"value":3,"qualification":"exact","evidence":"Three volunteers attended."}},"contract":{"id":"counts","language_table":"en","schema":true,"claims":[{"path":"#/participants","kind":"count"}]}}"""
    @test validate_input(request)["valid"]
    @test check(request)["summary"]["supported"] == 1
end

# Repository CI also supplies the full cross-language fixture suite.
if isdir(fixtures) || haskey(ENV, "JACQUARD_FIXTURES")
    fixture(name) = read(joinpath(fixtures, name * ".json"), String)

    @testset "Computed reports and validation helpers" begin
        for (operation, source, target) in ((check, "check_input", "check_output"), (audit_sizes, "funnel_input", "funnel_output"))
            report = operation(fixture(source))
            expected = JSON.parse(fixture(target))
            expected["jacquard_version"] = report["jacquard_version"]
            @test report == expected
            @test report == operation(JSON.parse(fixture(source)))
        end
        for (operation, raw, source) in (
            (validate_input, validate_input_json, "check_input"),
            (validate_output, validate_output_json, "check_output"),
            (validate_funnel_input, validate_funnel_input_json, "funnel_input"),
            (validate_funnel_output, validate_funnel_output_json, "funnel_output"),
        )
            @test operation(fixture(source))["valid"]
            @test !operation("{")["valid"]
            @test operation(fixture(source)) == JSON.parse(raw(fixture(source)))
        end
    end

    @testset "Failures, Unicode, exact integers and owned results" begin
        @test_throws OperationError check("{")
        @test_throws OperationError audit_sizes("{")
        input = JSON.parse(fixture("check_input"))
        input["extraction"]["records"][1]["participants"]["value"] = 999
        @test check(input)["summary"]["value_not_in_quote"] == 1
        huge = big(10)^40 + 7
        phrase = "Café enrolled $(huge) volunteers."
        input["document"]["text"] = phrase
        participant = input["extraction"]["records"][1]["participants"]
        participant["value"] = huge
        participant["evidence"] = phrase
        for _ in 1:30
            report = check(input)
            @test report["claims"][3]["literal_counts"] == [huge]
            @test report["claims"][3]["status"] == "supported"
        end
        @test_throws ArgumentError check_json("{}\0{}")
        @test_throws ArgumentError check_json(String(UInt8[0xff]))
        for (operation, source) in ((check_json, "check_input"), (audit_sizes_json, "funnel_input"))
            result = operation(fixture(source))
            @test JSON.parse(result)["ok"]
            @test result == operation(fixture(source))
        end
    end
end
