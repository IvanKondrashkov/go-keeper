FROM scratch

COPY bin/server /server
COPY migration /migration
COPY cert /cert

EXPOSE 8080
CMD ["/server"]