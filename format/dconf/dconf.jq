# GVariant value to plain JSON value
def _dconf_gvariant_torepr:
  def _f:
    if type == "object" then
      if has("elements") then .elements | map(.value | _f)
      elif has("entries") then
        ( .entries
        | map({key: (.key | _f | tostring), value: (.value | _f)})
        | from_entries
        )
      elif has("members") then .members | map(.value | _f)
      elif has("value") then .value | _f # variant or maybe with value
      else null # maybe nothing
      end
    else tovalue
    end;
  _f;

def _dconf_torepr:
  ( [ .root.items[]
    | select(.type == "value")
    | {key: .path, value: (.value | _dconf_gvariant_torepr)}
    ]
  | from_entries
  );
