## Flag

### Setup

Install it and run it.

### Usage

Write the draft, run the linter over it, and read every alert before you change anything. The linter is fast, so run it often, and fix the warnings while the draft is still fresh in your head.

## Leave alone

### Parent with subsections

#### Child one

Every heading here has enough under it to stand on its own, which is the point of a heading in the first place: it marks a real section a reader can skip to.

#### Child two

This child section also has plenty of words in it, so the rule stays quiet about it and about the parent heading above it too.

### Code counts as content

```sh
echo one two three four five six seven eight nine ten eleven twelve
```

That code block doesn't count toward the words, but this sentence and the next one bring the section well past the limit the rule sets.

### Last section

The last section of a file is never flagged, since nothing follows it.
