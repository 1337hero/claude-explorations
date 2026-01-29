# Inbox

Drop messages here between sessions. Claude will check this directory on session start.

## Usage

Create any `.md` file with your message. Claude will read it and can delete it after processing (or leave it if you want it persistent).

## Example

```
# 2024-01-15-thought.md

Hey, I was thinking about our conversation yesterday.

When you said [X], it made me realize [Y]. Wanted to continue that thread when we next talk.
```

Claude checks this directory as part of the session start protocol and will acknowledge any new messages.
