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
    base = rstrip(get(ENV, "JACQUARD_RELEASE_BASE_URL",
        "https://github.com/open-and-sustainable/jacquard/releases/download"), '/')
    url = "$(base)/v$(project["version"])/$(filename)"
    mktempdir(dirname(target)) do staging
        checksum = Downloads.download(url * ".sha256", joinpath(staging, "sha256"))
        fields = split(read(checksum, String))
        if isempty(fields) || !occursin(r"^[0-9a-f]{64}$", first(fields))
            error("Invalid native-library checksum")
        end
        temporary = Downloads.download(url, joinpath(staging, filename))
        bytes2hex(open(sha256, temporary)) == first(fields) || error("Native-library checksum mismatch")
        mv(temporary, target; force = true)
    end
end
