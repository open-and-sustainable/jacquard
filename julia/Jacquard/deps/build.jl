using Downloads
using SHA
using TOML

project = TOML.parsefile(joinpath(@__DIR__, "..", "Project.toml"))
arch = Sys.ARCH in (:x86_64, :amd64) ? "amd64" : Sys.ARCH in (:aarch64, :arm64) ? "arm64" : ""
system = Sys.islinux() ? "linux" : Sys.isapple() ? "darwin" : Sys.iswindows() ? "windows" : ""
if isempty(arch) || isempty(system) || (system == "windows" && arch != "amd64")
    error("Unsupported Jacquard platform: $(Sys.KERNEL)/$(Sys.ARCH)")
end
suffix = system == "windows" ? "dll" : system == "darwin" ? "dylib" : "so"
filename = "jacquard_$(system)_$(arch).$(suffix)"
mkpath(joinpath(@__DIR__, "lib"))
target = joinpath(@__DIR__, "lib", filename)
if haskey(ENV, "JACQUARD_LIBRARY_PATH")
    cp(ENV["JACQUARD_LIBRARY_PATH"], target; force = true)
elseif !isfile(target)
    base = "https://github.com/open-and-sustainable/jacquard/releases/download/v$(project["version"])/$(filename)"
    checksum = Downloads.download(base * ".sha256")
    expected = first(split(read(checksum, String)))
    occursin(r"^[0-9a-f]{64}$", expected) || error("Invalid native-library checksum")
    temporary = Downloads.download(base)
    actual = bytes2hex(open(sha256, temporary))
    if actual != expected
        rm(temporary; force = true)
        error("Native-library checksum mismatch")
    end
    cp(temporary, target; force = true)
    rm(temporary; force = true)
    rm(checksum; force = true)
end
