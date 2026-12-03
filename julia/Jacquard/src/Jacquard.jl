"""Deterministic evidence verification through Jacquard's native JSON interface."""
module Jacquard

using Libdl
using JSON

export check, audit_sizes, check_json, audit_sizes_json, OperationError,
    validate_input, validate_output, validate_funnel_input, validate_funnel_output,
    validate_input_json, validate_output_json, validate_funnel_input_json, validate_funnel_output_json

"""An operational failure; negative evidence findings remain in the report."""
struct OperationError <: Exception
    code::String
    message::String
end
Base.showerror(io::IO, error::OperationError) = print(io, error.code, ": ", error.message)

const native_handle = Ref{Ptr{Cvoid}}(C_NULL)
const native_lock = ReentrantLock()

function native_name()
    arch = Sys.ARCH in (:x86_64, :amd64) ? "amd64" : Sys.ARCH in (:aarch64, :arm64) ? "arm64" : ""
    system = Sys.islinux() ? "linux" : Sys.isapple() ? "darwin" : Sys.iswindows() ? "windows" : ""
    if isempty(arch) || isempty(system) || (system == "windows" && arch != "amd64")
        error("Unsupported Jacquard platform: $(Sys.KERNEL)/$(Sys.ARCH)")
    end
    suffix = system == "windows" ? "dll" : system == "darwin" ? "dylib" : "so"
    return "jacquard_$(system)_$(arch).$(suffix)"
end

function library()
    lock(native_lock) do
        if native_handle[] == C_NULL
            path = get(ENV, "JACQUARD_LIBRARY_PATH", joinpath(@__DIR__, "..", "deps", "lib", native_name()))
            isfile(path) || error("Jacquard native library is missing. Run Pkg.build(\"Jacquard\") or set JACQUARD_LIBRARY_PATH for development.")
            native_handle[] = Libdl.dlopen(abspath(path))
        end
        return native_handle[]
    end
end

function native_call(symbol::Symbol, input::AbstractString)
    value = String(input)
    occursin('\0', value) && throw(ArgumentError("JSON input must not contain an unescaped NUL character"))
    isvalid(value) || throw(ArgumentError("JSON input must contain valid UTF-8"))
    handle = library()
    operation = Libdl.dlsym(handle, symbol)
    release = Libdl.dlsym(handle, :FreeCString)
    pointer = ccall(operation, Ptr{Cchar}, (Cstring,), value)
    pointer == C_NULL && error("Jacquard returned a NULL result")
    try
        return unsafe_string(pointer)
    finally
        ccall(release, Cvoid, (Ptr{Cchar},), pointer)
    end
end

request(input::AbstractString) = String(input)
request(input::AbstractDict) = JSON.json(input)

"""Return the unchanged native evidence verification envelope as UTF-8 JSON."""
check_json(input::AbstractString) = native_call(:RunCheck, input)
"""Return the unchanged native audit envelope as UTF-8 JSON."""
audit_sizes_json(input::AbstractString) = native_call(:RunAuditSizes, input)

function report(input::String)
    result = JSON.parse(input)
    if !result["ok"]
        failure = result["error"]
        throw(OperationError(failure["code"], failure["message"]))
    end
    return result["report"]
end

"""Verify documentary evidence from a dictionary or JSON string and return the parsed report."""
check(input) = report(check_json(request(input)))
"""Compute a size audit from a request dictionary or JSON string."""
audit_sizes(input) = report(audit_sizes_json(request(input)))

for (name, symbol) in (
    (:validate_input, :RunValidationInput),
    (:validate_output, :RunValidationOutput),
    (:validate_funnel_input, :RunValidationFunnelInput),
    (:validate_funnel_output, :RunValidationFunnelOutput),
)
    raw = Symbol(name, :_json)
    @eval begin
        @doc "Return the exact native structural-validation JSON result." $raw(input::AbstractString) = native_call($(QuoteNode(symbol)), input)
        @doc "Return structural validity and issues for a request or report." function $name(input)
            result = JSON.parse($raw(request(input)))
            haskey(result, "error") && throw(OperationError("internal_error", result["error"]))
            return result
        end
    end
end

function __init__()
    native_handle[] = C_NULL
end

end
