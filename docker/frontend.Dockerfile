# node:24-bookworm-slim
FROM node:24-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f AS dev

WORKDIR /app
USER root
RUN corepack enable && chown node:node /app
USER node
COPY --chown=node:node frontend/package.json frontend/yarn.lock frontend/.yarnrc.yml ./
RUN yarn install --immutable
EXPOSE 5173
CMD ["yarn", "dev", "--host", "0.0.0.0", "--port", "5173"]

FROM node:24-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f AS build

WORKDIR /app
USER root
RUN corepack enable && chown node:node /app
USER node
COPY --chown=node:node frontend/package.json frontend/yarn.lock frontend/.yarnrc.yml ./
RUN yarn install --immutable
COPY --chown=node:node frontend/ ./
RUN yarn build

FROM node:24-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f AS prod

WORKDIR /app
# No corepack here: the runtime entry is plain node, so the package manager is
# not on the image at all.
USER root
RUN chown node:node /app
USER node
ENV TRIBUTARY_API_ORIGIN=http://tributary:8080
COPY --from=build --chown=node:node /app/dist ./dist
COPY --from=build --chown=node:node /app/server ./server
EXPOSE 5173
CMD ["node", "server/static.mjs"]
