def _bson_torepr:
  def _f:
    if .type == null or .type == "array" then
      ( .value.elements
      | map(_f)
      )
    elif .type == "document" then
      ( .value.elements
      | map({key: .name, value: _f})
      | from_entries
      )
    elif .type == "javascript_with_scope" then
      { code: (.value.code | tovalue)
      , scope: ({type: "document", value: .value.scope} | _f)
      }
    elif .type == "db_pointer" then .value | {ref: (.ref | tovalue), id: (.id | tovalue)}
    elif .type == "boolean" then .value != 0
    else .value | tovalue
    end;
  ( {type: "document", value: .}
  | _f
  );
