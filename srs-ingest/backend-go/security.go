package main

import (
 "encoding/json"
 "fmt"
 "net/url"
 "strings"
)

func securityRows(table string, q url.Values, target interface{}) error {
 data, err := doRequest("GET", "/rest/v1/"+table+"?"+q.Encode(), nil)
 if err != nil { return err }
 return json.Unmarshal(data,target)
}

func CheckPublishSecurity(key string) error {
 if key == "" || strings.HasPrefix(strings.ToUpper(key),"BANNED_") { return fmt.Errorf("invalid stream") }
 var revoked []struct{}
 if err := securityRows("security_banned_streams",url.Values{"stream_id":{"eq."+key},"select":{"stream_id"},"limit":{"1"}},&revoked); err != nil { return err }
 if len(revoked)>0 { return fmt.Errorf("revoked stream") }
 var channels []struct { ProfileID string `json:"profile_id"`; Status string `json:"security_status"` }
 if err := securityRows("channels_channel",url.Values{"stream_id":{"eq."+key},"select":{"profile_id,security_status"},"limit":{"1"}},&channels); err != nil { return err }
 if len(channels)!=1 || channels[0].Status!="active" { return fmt.Errorf("channel not authorized") }
 owner:=channels[0].ProfileID
 var users []struct { Active bool `json:"is_active"`; Email string `json:"email"` }
 if err:=securityRows("users_user",url.Values{"id":{"eq."+owner},"select":{"is_active,email"}},&users); err!=nil { return err }
 if len(users)!=1 || !users[0].Active { return fmt.Errorf("account inactive") }
 var bans []struct{}
 if err:=securityRows("security_banned_users",url.Values{"user_id":{"eq."+owner},"lifted_at":{"is.null"},"select":{"user_id"}},&bans); err!=nil { return err }
 if len(bans)>0 { return fmt.Errorf("account banned") }
 email:=strings.ToLower(strings.TrimSpace(users[0].Email))
 parts:=strings.Split(email,"@")
 if len(parts)==2 && (parts[1]=="gmail.com" || parts[1]=="googlemail.com") { email=strings.ReplaceAll(strings.Split(parts[0],"+")[0],".","")+"@gmail.com" }
 var emails []struct{}
 if err:=securityRows("security_banned_emails",url.Values{"email_normalized":{"eq."+email},"lifted_at":{"is.null"},"select":{"email_normalized"}},&emails); err!=nil { return err }
 if len(emails)>0 { return fmt.Errorf("email banned") }
 return nil
}
