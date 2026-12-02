default: run

run *args = "sample.gosh":
  @CGO_ENABLED=0 go build -o build/out .
  @./build/out {{ args }}

ci ci = "":
  #! /bin/sh

  if test -n '{{ ci }}'; then
    echo 'CI = true'
    export CI=true
  fi

  ./.ci.sh
