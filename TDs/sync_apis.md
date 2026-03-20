# Routes

`/v1/sync/probe`

`/v1/sync/process` - builds FFMPEG commands according to specifications
 - 

`/v1/sync/sticker`
 - Formats the given mp4 in a telegram sticker specifications
 - Params:
   - crop specifications
   - speed specifications
   - file format --> webm or telegram format
 - Validations:
   - file size limit
   - output file size limit
   - specifications fit check
