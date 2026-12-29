# Embra Pack

Embra Pack turns a repository into a container image without a Dockerfile. It is [Embra](https://embra.cloud)'s fork of
[Railpack](https://github.com/railwayapp/railpack) by Railway, used under the [MIT license](LICENSE). It is not made or
endorsed by Railway.

The fork stays small. What differs from Railpack 0.46.2:

- Adding an app variable no longer reinstalls the runtime and apt packages.
- NestJS and SvelteKit are reported as the detected runtime ([railpack#828](https://github.com/railwayapp/railpack/pull/828)).

`railpack.json` and the `RAILPACK_*` variables work as they do in Railpack. The Go module path is unchanged so that new
Railpack releases merge cleanly. Branch `main` follows Railpack, branch `embra` is ours.

Releases hold the Linux CLI and the digest of the BuildKit frontend image. Maintainers: see [EMBRA.md](EMBRA.md).
The rest of this page is Railpack's README, and its install commands install Railpack.

---

# Railpack

[![CI](https://github.com/railwayapp/railpack/actions/workflows/unit-tests.yml/badge.svg)](https://github.com/railwayapp/railpack/actions/workflows/unit-tests.yml)
[![Run Tests](https://github.com/railwayapp/railpack/actions/workflows/integration-tests.yml/badge.svg)](https://github.com/railwayapp/railpack/actions/workflows/integration-tests.yml)

Railpack is a tool for building images from source code with minimal
configuration. It is the successor to [Nixpacks](https://nixpacks.com) and
incorporates many of the learnings from running Nixpacks in production at
[Railway](https://railway.com) for several years.

## Getting Started

```bash
# Install mise & railpack
curl -sSL https://mise.run | sh
mise install github:railwayapp/railpack@latest

# start BuildKit container & let railpack know about it
docker run --rm --privileged -d --name buildkit moby/buildkit
export BUILDKIT_HOST='docker-container://buildkit'

# create a Next.js app
npm create next-app@latest my-app
cd my-app

# build and run the app!
railpack build .
docker run -p 3000:3000 -it my-app
```

Railpack automatically detects the project type (Next.js, in this case, but many languages & frameworks are supported!) and generates an optimized
container image.

**Note:** The above steps are for running Railpack locally to experiment and
test. If you deploy on [Railway](https://railway.com), Railpack
runs automatically when you push changes to your repository.

## Documentation

Full documentation for both operators (platforms, like Railway) and users (developers using Railpack to build their applications) is available at
[railpack.com](https://railpack.com).

## Contributing

Railpack is open source and open to contributions. See the
[CONTRIBUTING.md](CONTRIBUTING.md) file for more information.
