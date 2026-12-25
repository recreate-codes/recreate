# Writing a module

How to plan and write a good module, for any system that learners rebuild: a database, a framework, a compiler, a shell.
The examples come from Build your own Redis and Build your own GPUI.

**The learner always has something that runs, and it's always missing one obvious thing.** What the user of the system wants next
decides the order of the stages, not how the real system is designed inside.

## Choose what uses the learner's code

Something has to use it from the first stage on, and show what works and what's still missing. The best choice is what people use
with the real system. Switch to a new one when the old one has no real need for what comes next, and keep the learner's code:

| Challenge | What uses the learner's code | A first result |
| --- | --- | --- |
| A database server | A client that sends commands | `PING` gets an answer |
| A framework for apps | A small app that grows | A window opens |
| Version control | The real `git`, in a real repository | `git` shows a file that the learner's code saved |
| A programming language | A short program | It prints a number |
| A web server | A browser | A page says hello |

## What makes a module good

1. **There's a result right away.** The first stage is tiny, and it runs: a server that accepts a connection, a window that opens.
2. **The problem comes before the solution.** Let the learner run into it first, then give the idea that solves it, then its name.
3. **The obvious way comes first.** If the simple solution is good enough for now, let the learner use it. If it fails, show why.
4. **There's one new idea per stage**, and each stage has a result of its own.
5. **It has a rhythm.** Big stages sit apart, with small ones in between. The best small stage has a big effect. The hardest idea
   comes near the end.
6. **The learner writes all of it.** The starter only has what's needed to run and fail stage 1.
7. **The test does what a user does.** It uses the system from the outside, so the inside can look different for everyone.
8. **The end is something finished**, that the learner can show to someone.

The same ideas in two systems:

| | Redis | GPUI |
| --- | --- | --- |
| First result | The server accepts a connection | An empty window opens |
| Obvious way first | Answer `PONG` to everything, without reading the command | Write `self.count += 1` in the click |
| What breaks it | `ECHO` needs the argument, so now you parse | Rust refuses, because two owners need the counter |
| What the test does | Sends commands and reads the replies | Clicks and looks at the pixels |

## Every idea needs a reason

Never start from an idea of the real system and look for a reason to teach it. Ask where the learner's program gets stuck without
it. If a simpler way works, use that. The idea comes later, when something needs it, or never.

To check a stage, solve its problem without the new idea. If that's easy, the learner will wonder why they didn't.

## What to avoid

| Mistake | What happens |
| --- | --- |
| Starting with the architecture | A lot of work with nothing to show for it |
| A first stage with many files or ideas | The learner gives up before the first result |
| Names and types "for later" | One unused name is enough to confuse a beginner |
| Ready-made code for the hard part | The learner skips what they came for |
| A feature that's only there to teach an idea | A click count and a highest total, so that a counter needs events. Nobody wants them, and it shows |
| Every detail of the real system | It asks for things that nothing needs yet |

## Plan the module

1. Write the end first, as one sentence about what the user can do: "Set a key that disappears after a second", "Click, and the
   count goes up".
2. Start from what the last module ended with.
3. Go there in small steps, usually 8 to 12 stages. If a title needs an "and", split the stage.
4. Fill in one row per stage. If a cell is hard to fill, the stage is wrong:

   | Stage | What's missing now | What the learner does to notice it | What they see after | New names |
   | --- | --- | --- | --- | --- |

5. Write the solution of every stage and count its lines, before you write any page.
6. Then write the tests, the pages and the hints.

## Write a stage

- Aim for about 20 new lines, and at most 50. A few more are fine if the parts make no sense alone. Some languages need more
  lines than others, so count in the one you know best and compare stages with each other.
- Begin with what's missing, then show what it looks like when it works: a picture, a command and its reply, some output.
- Then say what to do. Give what the learner can't guess, such as a protocol, a file format or a signature, but not the code
  inside.
- Leave out every type, field, option and special case that this stage doesn't need. Add them when something needs them, even if
  a signature has to change.
- Explain a new word in a sentence, where it's first used.
- A stage where nothing looks different is fine now and then, if the page says why it's worth it.

Some work is hidden, such as saving to disk, speed or memory. Give it a result anyway:

- **Let it break first.** Stop the server, and the data is gone.
- **Show a number.** 10,000 rows took two seconds, and now they take no time.
- **Let the real tool judge.** It opens the file that the learner's code wrote.

## Write the hints

- The title is the learner's question or problem: "My closure is called twice for each click".
- Go from a nudge to nearly the code. None shows the whole stage.
- Give away how a library or a tool works, not what the stage teaches.
- Leave out what the compiler or the error message already says.
- If learners can pick a language, write hints that help in all of them.

## Write the test

- Use random values, so that a fixed answer fails.
- Test only what the page asks for.
- When it fails, say what was expected and what came instead.
- Run the earlier stages again, so that new code can't quietly break them.
- Run it against the real system. If that behaves differently, change the test, or say on the page what is simpler here.

## Before you publish

- [ ] The starter fails stage 1.
- [ ] Each solution passes its own stage and all earlier ones, and fails the next.
- [ ] A solution that is broken on purpose fails in the stage that teaches that part.
- [ ] The real system passes, apart from the differences that the pages name.
- [ ] Someone who hasn't seen the module has tried the first stages. Look at where they stop.

## An example

The first module of Build your own GPUI goes from nothing to a counter that you can click. The last column is from our solution:

| Stage | What's missing before it | New lines |
| --- | --- | --- |
| 1. Open a window | There's nothing to see | 23 |
| 2. Close it again | The close button does nothing | 6 |
| 3. Fill it with a color | The window is empty | 52 |
| 4. Let the app describe it | The app can't change what it shows | 32 |
| 5. Draw text | A color can't show a number | 43 |
| 6. Smooth the letters | The letters have rough edges | 14 |
| 7. Put it in the middle | The text sits in a corner | 25 |
| 8. Handle a click | The window ignores the mouse | 22 |
| 9. Count the clicks | The click can't change the counter | 56 |
| 10. Show the new count | The window still shows the old number | 15 |
| 11. Make clicks easy to write | Each click takes too much code in the app | 7 |

After stages 5 and 9, two of the biggest, comes a small one that changes a lot. The hard idea, two owners of one value, waits until
stage 9. By then there's a window to be proud of, and a reason to want the answer.

## These rules can change

They come from the modules we have so far, and few people have played those. When learners get stuck, fix the stage first, and
then the rule that allowed it.
