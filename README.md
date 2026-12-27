# Amp
A Minimalistic terminal music player.

Goals:
- [x] render a clean image
- [x] render a list of songs the image that can be used to play the music
- [x] make the backend to handle music playing
- [ ] rendering the waveform for each different song where the song timeline is
- [ ] have different settings for songs such as play/pause, etc
- [ ] have mpris? integration
- [ ] have a small db (txt?) that stores the music directories and user can choose when starting the application
- [ ] make it scalable according to different window sizes

## Running the app
```sh
git clone https://github.com/arenaallocator/amp
cd amp
go build . # needs go installed on system
mv amp ~/.local/bin # or wtv you have in path

amp # defaults to $XDG_MUSIC_DIR
```


# notes
the process ??
- user type amp
- it opens the default page
```
|----------|---------|
|   image  | queue   |
|          | / dirs  |
|----------|---------|
| player + controls  |
|----------|---------|
```
- user adds a directory and we recursively traverse and load each track metadata in memory
  - load each song one by one?? would that be slow. maybe pass it background idk
- render the list and on clicking play we start to play from index 0
- user can scroll through the list and play any song
