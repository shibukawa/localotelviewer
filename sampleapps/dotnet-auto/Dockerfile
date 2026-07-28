ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /src
COPY dotnet-auto-sample.csproj ./
RUN dotnet restore
COPY Program.cs ./
RUN dotnet publish --configuration Release --no-restore --output /out

FROM mcr.microsoft.com/dotnet/aspnet:8.0
ENV XDG_CACHE_HOME=/tmp/.cache
WORKDIR /app
COPY --from=localotelviewer /localotelviewer ./localotelviewer
COPY --from=build /out ./

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process-dotnet", "--listen", "0.0.0.0:19999", "--", "dotnet"]
CMD ["dotnet-auto-sample.dll"]
