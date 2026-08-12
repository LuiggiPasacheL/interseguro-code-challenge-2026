FROM node:22-alpine

ENV NODE_ENV=production
ENV PORT=3001

WORKDIR /usr/src/app

COPY package*.json ./

RUN npm ci --omit=dev && npm cache clean --force

COPY --chown=node:node . .

EXPOSE 3001

USER node

CMD ["node", "index.js"]
