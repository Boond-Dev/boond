FROM nginx:1.27-alpine

COPY build/ /usr/share/nginx/html/
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY docker-entrypoint.d/40-boond-config.sh /docker-entrypoint.d/40-boond-config.sh
RUN chmod +x /docker-entrypoint.d/40-boond-config.sh

EXPOSE 80
