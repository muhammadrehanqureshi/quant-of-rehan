package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// appVersion is the console's own version line, shown in the title and the
// usage text.
const appVersion = "4.0.21"

// hudBuild is the build number of this Windows HUD port. Owner order
// 2026-11-10: the bar and size build is 3.0.1, the toast encoding fix that
// follows it is 3.0.2, the return to build 21's bars is 3.0.3, the short
// centred bar that stays inside its own box is 3.0.4, the ten box flat bar
// with the price before it on the KSE100 tile is 3.0.5, the longer bar with the
// right aligned tile row is 3.0.6, the source orb, the new close times and the
// BUY= FLOW row are 3.0.7, the ten box bar, the left aligned ORDER FLOW
// headings and the bigger orb are 3.0.8, the signal SCORE, the longer box
// pitch and the aligned leader block are 3.0.9, the full dot face, the
// ten percent slower turn, the unbroken bars and MARKET OPENING are 3.0.38,
// the 3D orb return, the continuous centred bar rule and the KSE100 breadth
// thresholds are 3.2.3, TOP PERFORMERS, the symmetrical frame and the half
// speed globe are 3.2.4, the matching left tiles, the five eighths bars and the
// unsigned NET DELTA are 3.2.5, the separate SEARCH and SECTORS tiles, the blue
// cursors, the pre and post market times and the half block bars are 3.2.6, and
// the centred bars, the day's market times, the single diamond and the denser
// globe are 3.2.7, the lit globe and the taller bold bars are 3.2.8, the right
// aligned telemetry, the B/S/U FLOW row and the ALERTS LOG search are 3.2.9,
// and the restored 3.2.6 globe, the centred rectangle bars and the day's FLOW
// sides are 3.3.0, the seamless full-cell bars, the two scanner sorts, the
// VERSION before RELAY order and the leader PKR label are 3.3.1, the centred
// heavy-rule bars and the even 900 dot globe are 3.3.2, the KSE100 style
// CUSTOM SCRIPS OF VOLUME with its six sorts, the fifteen second LIVE window,
// the clock on the index line, the 15:49 and 16:49 close and the 100,000
// request tile are 3.3.3, the ten percent taller bold bar, the one column sort
// list and the trimmed RELAY and REQUESTS rows are 3.3.4, and the clock above
// the index line and the traded volume gate on TOP PERFORMERS are 3.3.5, and
// the one bar on every page, green for the buyers' share and red for the
// sellers', with the NET DELTA after it and in a column of its own on ORDER
// FLOW, is 3.3.6, and the withdrawn / searches hint, the left aligned NET
// DELTA and the one live price and change pair on ORDER FLOW are 3.3.7, and
// the one measured pair behind every bar, the 09:00 scan start, the fixed
// change column on the scanner and the withdrawn ESC clears note are 3.3.8,
// and the three withdrawn hints, the withdrawn scrip count and the capital feed
// note are 3.3.9, the centred rectangle bars are 3.4.0, and the diamond in the
// search list, the withdrawn search prompt and the full block bars are 3.4.1,
// and the rectangle bars, the UNCLEAR column and the one gutter are 3.4.2, and
// the seamless bars and the one second index are 3.4.3, and the slash search
// key on every page that has a search box is 3.4.4, the two step-back hints of
// 2026-11-12 are 3.4.5, the owner's new icon picture is 3.4.6, the themes
// column, the home footer and the board floor are 3.4.7, and the facts column
// with a NET DELTA on every bar is 3.4.8, and the leader bar back on the
// KSE100 tile with one price column is 3.4.9, and the three PRICE ALERT slots
// with their own chime on the ALERTS page and the C calculator on the SCANNER
// page are 3.5.0, and the 08:55 scan start, the Friday 09:00 market opening,
// the scanner's sector percentages, the ORDER FLOW NET DELTA order and the
// KSE100 layout with an unsigned NET DELTA are 3.5.1, and the bar split on its
// own cells, the SCRIP label, the calculator tile below CUSTOM SCRIPS and the
// six sector rows are 3.5.2, and the protected ALERTS LOG, the right hand sector
// percentages, the numbered sort menu, the calculator hints and the KSE100
// column repair are 3.5.3, and the relay's live status, the search tile's one
// volume line, the arrowed sector percentages, the equal ALERTS boards and the
// red break orb are 3.5.4, and the green P footer key, the quiet ALERTS LOG
// with its blank row, the uncut log and the full ORDER FLOW U sentence are
// 3.5.5, and the 20 percent shorter search boxes with their centred hints, the
// C calculator key and the A price-alert key are 3.5.6, and the ORDER FLOW
// NET DELTA % column and sort are 3.5.7, and the weekend telemetry, the left
// fitted search hints, the quieter PRICE ALERTS form and the KSE100 inset are
// 3.5.8, and the padded search hints, the unbracketed alert sentence and the
// full NET DELTA label are 3.5.9, the stored-session sentence, the KSE100
// right shift and its broker-feed footer are 3.5.10, and the KSE100 value
// group's two cell shift, the blank rows around every search box and the full
// arrow-key instruction are 3.5.11, and the W/L record on LATEST SIGNAL, the
// KSE100 bar on the percentage row without NET DELTA, the quiet ALERTS and
// calculator frames, the bare PSX'S KMIALL INDEX line and the CUSTOM SCRIPS
// hint without its full stop are 3.6.2, and the SECTORS UP and DOWN selection,
// the CUSTOM SCRIPS LEFT and RIGHT selection, ENTER on either tile and the one
// fixed B, S, U and T column set are 3.6.3. Build 115 is 3.7.0, the
// share-based big-order alert and the calculator and volume-column layout.
// Build 116 is 3.7.1, the feed light that follows the quotes feed alone.
// Build 117 is 3.7.2, the session words, the KSE100 footer and the split
// board and alert floors. Build 118 is 3.7.3, the full-market quote answer
// that no longer freezes the FEED row. Build 119 is 3.7.4, the quiet empty
// boards and the KSE100 price and U alignment. Build 120 is 3.7.5, the scan
// clock and the quote watchdog that keep pre, live and post moving. Build 121
// is 3.7.6, the priced ALERT boards, the owner's alert sentence and the wider
// ORDER FLOW percentage. Build 122 is 3.7.7, the aligned B/S/U/T fields, the
// fixed sector arrow column and the equal ALERT boards. Build 123 is 3.7.8,
// the feed that says LAGGING when its values stand still, the one diamond in
// CUSTOM SCRIPS and the two cell gutter after every B, S, U and T value.
// Build 124 is 3.7.9, the calculator's six cell price-to-quantity gap, the
// owner's B/S/U/T spacing, the UNCLEAR order chip, the shortened REQ row and
// the quantity-based large-print footer. Build 125 is 3.8.0, the PRICE
// DIFFERENCE tile in front of POSITION CALCULATOR, the halved SCANNER row, the
// one blank row between ALERTS LOG entries and the single shade red orb.
// Build 126 is 3.8.1, the owner's new QoR.png as the application icon.
// Build 127 is 3.8.2, the two second big-order flash, consecutive ALERTS LOG
// rows with the current day move, the 08:00 stored-session clear, the
// calculator pair's new order and gutter, D for PRICE DIFFERENCE and the new
// FIRST PRICE and SECOND PRICE fields. Build 128 is 3.8.3, the three second
// live poll, the slower metadata tiles, and a LIVE window that covers one
// broker cycle instead of expiring after five seconds. Build 129 is 3.8.4, the
// five space calculator gaps, the PKR dash order, the full PRICE DIFFERENCE
// label, one blank row above the calculator pair, the nine digit KSE100 volume
// fields, and the pre-open ORDER FLOW rows that keep every KMIALL scrip listed.
// Build 130 is 3.8.5, the one dash on an empty PRICE DIFFERENCE, the KSE100
// values written immediately after their '=' with the padding after them, and
// the comma after S and U while their labels stay on the same cells. Build 131
// is 3.8.6, the SEARCH and SECTORS boxes without the row above them, the three
// scrips and six sorts at the owner's short window, the KSE100 B/S/U/T shape on
// every list, and the stored session cleared only from 08:00 to 08:55. Build
// 132 is 3.8.7, the comma after B and S in their value ink and the ALERTS LOG
// search box without the row above it. Build 133 is 3.8.8, the stored session
// cleared at 08:55 on every market day, including on a window opened late.
// Build 134 is 3.8.9, the ALERTS LOG beside the scanner's SEARCH tile, the
// calculator's PKR only on a total, and the unsigned difference in its
// direction ink. Build 135 is 3.8.10, the four second big-order banner and the
// soft comma after B, S and U on every list. Build 136 is 3.8.11, the U comma
// withdrawn because the ampersand already separates U from T, the SEARCH tile
// without its key instruction, the right aligned SECTORS percentages, the
// CUSTOM SCRIPS scrips on the right of their menu, and the five space gap
// before the ALERTS LOG price group. Build 137 is 3.8.12, the ALERTS LOG
// search box restored, the SEARCH tile's T, BARS, NET DELTA and NET DELTA %
// ledger, the persisted REQ total and the five second LIVE window. Build 138
// is 3.8.13, the side-capture correction: the previous book decides an
// increment, and the boards use the relay's own measured pair. Build 139 is
// 3.8.14, the one second live poll and the exact timing on the SCANNING tile:
// the relay is read every second, and the broker refreshes one stock every
// 23.98 seconds. Build 140 is 3.8.15, the ALERTS and SCANNER search ledgers
// split by page, the S key on the ALERTS SEARCH tile, the five space sector
// price gap, the scrip spacing on CUSTOM SCRIPS and the KSE100 bar above the
// current price. Build 141 is 3.8.16, the exact SCANNING sentence, the right
// side open-sector price, the aligned down percentage, the CUSTOM SCRIPS quote
// on the T column, the right side ALERTS LOG price and percentage, HIGH & LOW,
// the left SEARCH bar and EVERY SECOND on TELEMETRY and KSE100. Build 142 is
// 3.8.17, the post-market phase starting at 15:32 Monday to Thursday and 16:32
// on Friday instead of the trading close two minutes earlier. Build 143 is
// 3.8.18, one quote group on every tile: a spaced NET DELTA, the word at before
// the ALERTS LOG price, the KSE100 NET DELTA in front of the percentage, the
// SECTORS and CUSTOM SCRIPS price columns, and the standard heading diamond on
// both big-order boards. Build 144 is 3.8.19, the SCANNER SEARCH tile joining
// NET DELTA and NET DELTA % with an ampersand and exactly one cell after the
// label, and the KSE100 quote keeping both figures on a tile too narrow to
// hold them beside the price. Build 145 is 3.8.20, the KSE100 quote group on
// the tile's right edge, both SEARCH tiles reading NET DELTA= and NET DELTA %=
// with an ampersand between them, five scrips in an open SECTORS list with the
// rest a scroll away, the diamond back on the SECTORS heading, the LATEST
// SIGNAL score re-scored on every scan, and MARKET BREADTH's bullish mark at
// +1000 points. Build 148 is 3.8.23, the SECTORS tile opening the group the
// arrows marked instead of the row under a resting pointer, its list wrapping
// from the last sector to the first, and the PRICE ALERTS number and EMPTY word
// standing on the BIG BUYING NOW board's own cells. Build 149 is 3.8.24, both
// ALERTS boards holding PKR on one column with the price right aligned in its
// own field, the CUSTOM SCRIPS quote group standing on the tile's own right
// edge, and ORDER FLOW ending PRICE, CHANGE, HIGH, LOW, BID and ASK on their
// column's right edge so the two cells a short figure left behind are gone.
// Build 150 is 3.8.25, ORDER FLOW without its serial column so the table
// starts on SYMBOL, its five price fields measured at eight cells so SYMBOL to
// PRICE, CHANGE to HIGH, HIGH to LOW, LOW to BID and BID to ASK each stand one
// cell closer, the closed SECTORS tile's overall percentage one cell further
// right, and MARKET BREADTH reading BULLISH at or over +1000 points and BEARISH
// at or under -1 point, with FLAT between them.
// Build 151 is 3.8.26, the Friday break's banner and notification naming the
// 14:15 restart, and the red globe's one shade from its middle to its edge.
// Build 152 is 3.8.27, the day's three calls each scored above 80 out of 100,
// and the executable's file version stamped from the HUD build instead of the
// fixed 3.8.20.0 every earlier build carried.
// Build 153 is 3.8.28, ORDER FLOW's "#" numbering back on the panel's first
// cell with the SYMBOL to PRICE gap two cells tighter, the CUSTOM SCRIPS NET
// DELTA right aligned so every M ends on one cell, the green orb in one shade
// like the red one, and the FEED row reading NO FEED when the relay answers
// without any quotes table.
// Build 154 is 3.8.29, NAVY BLUE & WHITE deleted so the palette is the
// owner's three, ORDER FLOW's numbers on the "#" cell with a full stop after each,
// the CUSTOM SCRIPS NET DELTA in a field only as wide as its widest figure and
// two cells inside the tile, and the STALE words dropped from ORDER FLOW's
// rows.
// Build 155 is 3.8.30, the console window wearing the build's own icon on the
// title bar, in Alt+Tab and on the taskbar while it runs, with the icons it had
// put back on exit.
// Build 147 is 3.8.22, the KSE100 quote group on the line that
// carries T at the owner's own window with its bar above the price, the volumes
// giving up their thousands commas there rather than any digit, and ORDER FLOW
// keeping its BARS, NET DELTA and NET DELTA % columns with one cell between the
// columns. Build 146 is 3.8.21, HIGH and LOW on ORDER FLOW after CHANGE,
// four scrips in an open SECTORS list, the CUSTOM SCRIPS scrip on two rows with
// its quote against the tile's right edge, the KSE100 quote group on the volume
// line with NET DELTA last and its bar above the price, the PRICE ALERTS boxes
// naming the scrip and the price with the scrip box listing every match, no
// broker refresh line on the BUILD VERSION & RELAY tile, the boards putting the
// percentage beside the price, and an ALERTS LOG that keeps the price and the
// percentage it was written with. Build 158 is 3.8.33, the password gate the
// owner asked for and the green globe in one shade of green. Build 159 is
// 3.8.35, the LATEST SIGNAL tile's three calls side by side with six cells
// between them, and the opening range law's calls. Build 161 is 3.8.36, the
// ALERTS boards' price, percentage, quantity and bar stepped left as one group
// with NET DELTA and its figure right after the bar.
//
// 3.8.34, the gate drawn as one of the build's own tiles with its blinking box
// cursor, and the KSE100 leaders' U= and & T= back on shared columns.
//
// Build 172 is 4.3.4, the owner's 2026-11-25 orders: the yellow diamond the
// flagged rows carried is gone from BIG BUYING NOW and BIG SELLING NOW, each
// row's NET DELTA is the reading at the moment that transaction printed
// instead of the live pair restamped onto it, the PRICE ALERTS tile wears the
// boards' own alternating shades, a price alert reads "<scrip> hit its price
// alert of PKR <price>", an opened SECTORS tile keeps one blank line under its
// search box with the scrips one cell further right, and T's figure is bold
// like B's and S's.
//
// Build 171 is 4.3.3, the owner's 2026-11-25 next order: the post-market
// window (15:32 to 15:49 Monday to Thursday, 16:32 to 16:49 on Friday) is a
// scanning window whose post-close session prints real trades, so the HUD's
// detector counts them and the boards, the KSE100 leaders and the ALERTS LOG
// move after the close instead of holding the 15:30 rows.
//
// Build 170 is 4.3.2, the owner's 2026-11-25 order: the percentage and the PKR
// label step one cell left on BIG BUYING NOW and BIG SELLING NOW while each
// price keeps its own field, the ALERTS LOG opens one more space between the
// scrip and were bought or were sold and holds one width for the verb so at
// starts on one cell for either side, and a value the relay never sent reads
// N/A instead of n/a.
//
// Build 169 is 4.3.1, the same day's next order: both ALERTS boards wear the
// heading ink every other tile wears, each transaction at or above 50k stands as
// its own row, the ALERTS LOG reads in columns from the quantity onwards, and the
// percentage is right aligned in its field on every page.
//
// Build 168 is 4.3.0, the same day's next order: CUSTOM SCRIPS OF VOLUME starts
// every NET DELTA figure on the one cell the widest figure starts on, the WATCH
// LIST drops the MY ORDER chip and reads its seven ORDER FLOW orders, and both
// ALERTS boards keep the price and the percentage each transaction printed at.
//
// Build 167 is 4.2.10, the same day's next order: the WATCH LIST's footer
// sentence is one ink, the word del included.
//
// Build 166 is 4.2.9, the same day's next order: the ORDER chips read CHANGE,
// NET DELTA, NET DELTA %, BUYING VOLUME, SELLING VOLUME, TOTAL VOLUME and
// UNCLEAR on ORDER FLOW and WATCH LIST alike, and the WATCH LIST tile says
// Press "/" to add.
//
// Build 165 is 4.2.8, the same day's next order: BIG BUYING NOW and BIG SELLING
// NOW name each observed transaction at or above 50k as its own row instead of a
// stock's running minute total, the WATCH LIST keeps one blank line under its
// box, its instruction stands on the panel's own last row, and the tab bar
// carries TAB, R and Q on that page again.
//
// Build 164 is 4.2.7, the same day's next order: the WATCH LIST's box asks for
// a KMIALL scrip and its footer carries the one sentence that says how to take
// a scrip out, its rows are numbered as ORDER FLOW numbers its own with no
// diamond under the #, its list takes the ORDER line of chips, the bar column is
// headed BAR everywhere, and SCRIP keeps one more blank cell before PRICE on
// ORDER FLOW and WATCH LIST alike.
//
// Build 163 is 4.2.6, the same day's next order: the LATEST SIGNAL tile writes
// each call as its own block, CALL n/3 over SCRIP, SCORE, ENTRY TIME, ENTRY
// PRICE, TARGET PRICE and STOP LOSS, five blank cells after the longest line of
// the block before it, and every page's footer carries TAB, R and Q alone.
//
// Build 162 is 4.2.5, the owner's 2026-11-24 orders: the ORDER FLOW page's
// first column is headed SCRIP and its values stand on the left, under the
// headings that name them, with the five price fields one cell narrower; the
// ALERTS LOG names its 100k floor and the slash key on its own edge; the
// boards carry the NET DELTA figure alone, right after the bar, one space
// tighter in front of it; the gate is headed SIGN IN; and the WATCH LIST page
// stands before SETTINGS.
// Build 173 is 4.3.5, the owner's 2026-11-25 orders: every percentage in the
// build starts its figure on one cell, so a 10% move and above stands on the
// column a 9% move stands on in the ALERTS LOG and on both boards; the WATCH
// LIST page keeps one more cell between its CHANGE column and HIGH, so a two
// digit change never runs into the high beside it.
// Build 174 is 4.3.6, the owner's 2026-11-26 orders: the WATCH LIST page's box
// searches as he types, so one letter puts every scrip that starts with it on
// the page and a tap adds the one he picks; the TELEMETRY tile closes the LINK
// latency with a full stop and opens Synced with a capital; and the right
// password shows the basmala in Arabic, then QUANT OF REHAN, before the HUD.
// Build 175 is 4.3.7, the same day's correction: the sign in banner carries the
// basmala alone, the owner's own words drawn as joined Arabic so the console
// shows them in their own reading order, and nothing is drawn after them.
// Build 176 is 4.3.8, the owner's 2026-11-26 correction: the console cut every
// Arabic letter at its cell's edge, so the banner is now a picture of the same
// words drawn as braille dots, whole and joined, and nothing follows it.
// Build 177 is 4.3.9, the same day's order: the banner stands at half the
// width, so the words sit in the middle of the gate as a mark.
// Build 178 is 4.4.0, the same day's six corrections: the banner is solid
// blocks with one mark for the whole phrase, the LINK line keeps one space
// before Synced, the FEED row drops the typical stock's age, the ADV/DEC slash
// is white, the CUSTOM SCRIPS quote group is measured on the whole table so all
// six sub menus line up, PKR keeps one space before a two digit price, and the
// WATCH LIST's search answers in its own box.
// Build 182 is 4.4.4, the owner's 2026-11-27 order after two rejected banners:
// "these are not even the words as I told you. do this type "chcp 65001" type
// "echo ﷽" ... make bigger, the banner should take about 40% of the screen."
// The banner is the one ligature character U+FDFD, and the gate draws its own
// shape, asked of Windows' text engine, as solid blocks across about 40% of the
// gate's rows; if that shape cannot be drawn the ligature itself stands on the
// middle row. Nothing else is drawn on the gate either way.
// Build 183 is 4.4.5: the same order carried further, "can you display PNG/JPG/
// JPEG pictures as the display banner if I give you?", with his own artwork in
// windows/assets/banner taking the gate instead of any glyph rebuilt from a
// font, and ONLINE, ON and the big order size green on SETTINGS.
// Build 184 is 4.4.6, the owner's 2026-11-27 correction of that banner: "this
// is not right. this is right image ... only use this image as the welcome
// image, DO NOT RENDER IT, just have this exact image as the welcome banner."
// The sampled blocks are gone from the welcome: the picture itself is shown in
// a window of its own over the gate, every pixel the file's own, and the cell
// banner is only the fallback for a platform or a run without that window.
// Build 185 is 4.4.7, the owner's report on 184: "you have made the picture too
// wide and also, the program crashed after just showing the banner", with the
// theme names white and the SECTORS list's PKR placed as CUSTOM SCRIPS OF
// VOLUME places its own. The picture's window now answers its messages, so
// Windows no longer calls the programme hung; it measures in screen pixels, so
// Windows' display scaling no longer widens it; and it never stands wider than
// the window the gate is drawn in.
// Build 186 is 4.4.8, the owner's report on 185: "these are the changes for the
// windows build, the application still got hung for about 1 or 2 seconds,
// reduce the banner's image size by 35% from it's current size." The picture is
// 4417 by 1282 pixels, and reading it, laying its 5.7 million pixels over the
// gate's colour and making and painting its window all ran on the gate's own
// thread before its first frame: that was the second or two the programme stood
// still. Every step of it happens on a thread of its own now, so the gate draws
// and answers while the picture is made. The picture itself stands at 65% of
// the size it stood at on 185, whichever of its file, the console's width or
// the screen's work area decided that size.
// Build 187 is 4.4.9, the owner's order of 2026-11-27: on TELEMETRY's FLOW row
// only the three values keep an ink, green for B, red for S and yellow for U,
// while the letters, both equals signs, the ampersand and the commas wear
// FLOW's own soft ink; the WATCH LIST writes the average change of its scrips
// four blank rows under the last of them; and a row with no figure keeps one
// dash in each of its NET DELTA columns instead of two in the second.
// Build 188 is 4.5.0, the owner's order of 2026-11-28: the welcome is his
// picture's own ink drawn in one dot a cell, the picture's window withdrawn
// because it hung the build; the WATCH LIST's average change reads two
// decimals with no quotes two blank rows under its last scrip; the ALERTS
// boards and log stand one space after PKR with every figure starting on the
// one cell; and the build's console opens on the middle of its monitor.
// Build 189 is 4.5.1, the owner's order of 2026-11-28: "the build's
// screen/interface is still not in the center of the console", so the window
// the build is seen in is watched for the first seconds and kept on the middle
// of its monitor through the size Windows gives it late, and the welcome banner
// is withdrawn from the build, so the right password opens the HUD at once.
// Build 190 is 4.5.2, the owner's order of 2026-11-28: ORDER FLOW's foot drops
// the centred dot and says "and above." one space after the full stop; the
// opened SECTORS list carries PKR and its figures one cell further left; the
// PHASE word wears the law of its side, OPEN green and CLOSED red; and both
// lock sorts hold the exchange's own circuit instead of the app's capped move
// mark, so a five percent scrip is no longer named as locked.
// Build 191 is 4.5.3, the owner's order of 2026-11-28: TELEMETRY's FLOW row
// carries B, S and U bold, the KSE100 leaders carry U bold, ORDER FLOW's top
// line carries its T bold after MEASURED, the ORDER FLOW foot drops the word
// "large", the opened SECTORS list takes the PKR column one cell further left,
// the gate answers the right password with "Welcome back! Mr. Rehan." and a
// wrong one with the taunt, and the console is centred by its text area.
// Build 192 is 4.5.4, the owner's order of 2026-11-28: the gate greets the right
// password with "Welcome back, Mr. Rehan!", the comma before his name and the
// mark at the end as he writes it, and no other word of that line changes.
// Build 193 is 4.5.5, the owner's order of 2026-11-29: the opened SECTORS list
// takes PKR and its figures one cell further left, and a console Windows hands
// over maximised is put back to its normal size and centred.
// Build 194 is 4.5.6, the owner's order of 2026-11-29: the opened SECTORS list
// sizes its price field to the widest figure it lists, so a 26,500.00 ends
// inside the field instead of touching the arrow, and the quote group takes one
// more cell left.
// Build 195 is 4.5.7, the owner's order of 2026-11-29: ORDER FLOW shows one
// scrip fewer so a blank line stands between its last row and the U foot, and
// the blue cursor diamond leaves the SECTORS and CUSTOM SCRIPS lists.
//
// Build 203 is 4.6.4, the owner's order of 2026-12-01, the day's second: the
// intraday law the HUD relays is the VWAP reclaim and -1 sigma band bounce,
// long only on completed 5 minute bars, and the Kalman z score law it replaces
// is gone. No screen changed, because the HUD paints whatever text the relay
// sends it, so the version moved to carry the new law alone.
//
// Build 202 is 4.6.3, the owner's order of 2026-12-01: the BAR column on the
// WATCH LIST and ORDER FLOW pages reads the page's one dash when the row has no
// measured split, the notification body is built from the very market frame
// that raised it so an open market can never be told it is closed, and both
// ALERTS boards stand their transactions newest first.
//
// Build 201 is 4.6.2, the owner's order of 2026-11-30: "on the TELEMETRY tile,
// change NET DELTA word to \"KMIALL'S NET DELTA\". and write \"FLOW/S\" instead
// of \"FLOW\"" - the flow row's heading is FLOW/S and the delta row's heading
// names the index it measures, while both rows keep their figures and cells.
//
// Build 200 is 4.6.1, the owner's order of 2026-11-30: "when I scroll through
// WATCH LIST page, I see the scrip's number getting highlighted, make this
// change for the ORDER FLOW page as well" - the scrip ORDER FLOW's UP and DOWN
// keys sit on carries its own number in the hot ink, and those keys walk that
// mark through the page, so the first key lights the page's first scrip, HOME
// and END put it on the first and on the last, and the number stays in the
// window the keys walk into.
//
// Build 199 is 4.6.0, the owner's order of 2026-11-30: on BIG BUYING NOW and
// BIG SELLING NOW every quantity starts on the one cell the widest quantity
// starts on, and the bar keeps the column it always stood in.
//
// Build 198 is 4.5.10, the owner's order of 2026-11-30: on the ALERTS LOG every
// quantity starts on the cell the widest quantity starts on, so the 100k that
// stood three cells in stands where a 248.56k stands, while shares, of, the
// scrip and the verb keep their own one cell.
//
// Build 197 is 4.5.9, the owner's order of 2026-11-30: DOWN on the last scrip of
// the WATCH LIST and ORDER FLOW lists lands on the first scrip, and UP on the
// first lands on the last, so neither list traps the keys at its edge; and the
// ALERTS LOG starts every quantity on one cell, so a 100k stands where a 248.56k
// stands instead of three cells in.
//
// Build 196 is 4.5.8, the owner's order of 2026-11-30: every empty column on the
// WATCH LIST and ORDER FLOW lists reads one dash instead of N/A, and the scrips
// stay on ORDER FLOW while the day is empty, so the page is never blank before
// the open.
//
// Owner order 2026-11-24: the HUD ships as 4.2.5. The version never reads a
// part above ten on either build: 3.10.10 is followed by 4.0.0, and .11 never
// exists.
//
// Build 204 is 4.6.5, the owner's order of 2026-12-01, the day's third: the
// ALERTS page keeps its own SEARCH tile, so a search typed there no longer
// opens on the SCANNER page, the blue diamond leaves the PRICE ALERTS slots,
// and the scrolled row's number highlights on PRICE ALERTS, SECTORS and
// CUSTOM SCRIPS OF VOLUME.
//
// Build 205 is 4.6.6, the owner's order of 2026-12-01: the numbering on PRICE
// ALERTS, SECTORS and CUSTOM SCRIPS OF VOLUME keeps its highlight and loses the
// bold, the KSE100 tile no longer writes a BUYING NOW line under its three
// leaders, and the ALERTS LOG pulls PKR, its values and the percentage up
// against the at that leads into them, with one space between.
//
// Build 206 is 4.6.7, the owner's order of 2026-12-02: ORDER FLOW and WATCH
// LIST read ORDER BY, with five cells between it and CHANGE, the ORDER FLOW
// table holds only the relay's KMIALLSHR members, and no scrip priced under
// 17 PKR a share is held anywhere in the HUD because its commission eats the
// trade.
//
// Build 207 is 4.6.8, the owner's order of 2026-12-02 (second pass): the
// TELEMETRY tile writes ONE green dash in front of TOP PERFORMERS on a shut
// day instead of the white pair, and ORDER FLOW fills the members the broker's
// frozen frames left blank from the exchange's own table.
//
// Build 208 is 4.6.9, the owner's order of 2026-12-02 (third pass): the ORDER
// FLOW header names the relay's own KMIALL universe and its table lists only
// the scrips the relay sent, so the page can no longer read 324 scrips when
// KMIALLSHR holds 297.
//
// Build 211 is 4.6.9, the owner's order of 2026-12-03: the first theme reads
// CYAN & NAVY BLUE on the THEMES tile, SETTINGS writes every word in the
// page's white and keeps only the green, the red and the cyan, the ORDER BY
// chips stand in the middle of the WATCH LIST and the ORDER FLOW pages while
// the two words keep their cells, ENTER no longer throws the ORDER FLOW list
// to NET DELTA, the two SCANNER tiles say how to leave them while they hold
// the keys, the line under MEASURED names the scrips the feed could not split,
// and the ALERTS LOG moves were and everything after it one cell to the left.
//
// Build 212 is 4.6.9, the owner's order of 2026-12-03 (second pass): the two
// SCANNER tiles write "Press "tab" to go to next and "esc" to leave" on the
// same row as their own calculate hint, in its place, while they hold the keys,
// so the pair keeps its four rows, and an opened SECTORS tile shows four of its
// scrips at once, scrolling only when the sector carries more than four.
//
// Build 213 is 4.6.9, the owner's order of 2026-12-03 (third pass): the ORDER
// FLOW page draws no filler under its split line, so "the rest of the book is
// measured" is gone while ORDER BY and the table keep their cells, and the
// SETTINGS names and fact keys wear the soft left hand ink they wore before
// build 211 again, with every value still white and the green and the red
// states unchanged.
//
// Build 221 is 4.6.9, the owner's order of 2026-12-05 (fifth pass): NO SCRIP
// RIGHT NOW, SIR! moves one line further down, so it stands on TODAY'S
// CANDIDATE's middle row again, and on ORDER FLOW the row that was still
// reserved under the split note is gone, so ORDER BY and every line under it
// stand one line higher and the table gives the window one more scrip, 25 at
// the owner's own window.
//
// Build 220 is 4.6.9, the owner's order of 2026-12-05 (fourth pass): NO SCRIP
// RIGHT NOW, SIR! stands one row above the tile's middle, and on ORDER FLOW a
// column the feed has no value for reads one bold dash whose B wears the buy
// green and whose S wears the sell red.
//
// Build 219 is 4.6.9, the owner's order of 2026-12-05 (third pass): the
// SECTORS tile keeps one height whether a sector is open or shut and an opened
// sector shows five of its scrips at once, NO SCRIP RIGHT NOW, SIR! stands on
// the tile's true middle row, the two ALERTS boards are headed BUYING and
// SELLING with QTY 20k to 50k on both and list the 20k to 50k transactions,
// and the ALERTS LOG records 50,001 shares and up while the BIG ORDER SIZE
// setting names only the print that rings.
//
// Build 218 is 4.6.9, the owner's order of 2026-12-05 (second pass): the
// yellow market banner stays four seconds instead of twenty and loses the word
// Karachi; ORDER FLOW's unsplit scrips read one dash in each of B, S and U
// instead of the words no split, and the page no longer counts them; the
// SECTORS list lights the chosen group's number alone and leaves its name
// unbold; TODAY'S CANDIDATE centres NO SCRIP RIGHT NOW, SIR! in its tile and
// names a scrip on continuous buying alone, because a liquid scrip's price
// moves while it is being accumulated.
//
// Build 217 is 4.6.9, the owner's order of 2026-12-05: TODAY'S CANDIDATE is
// the quiet accumulation tile, so it watches every KMIALL scrip the feed
// carries and names the one taking a fresh chunk of a thousand shares or more
// on each of its last three distinct readings while its price does not go up.
// A repeated reading is no longer appended, because the one second poll filled
// the window with copies of one venue update and no run could be seen, and a
// reading below the last one starts the history again as a new baseline.
//
// Build 216 is 4.6.9, the owner's order of 2026-12-04 (fourth pass): the
// intraday strategy is retired, so its LATEST SIGNAL tile and the cards behind
// it leave the build and TODAY'S CANDIDATE stands in their place, naming the
// one scrip being bought in a continuous run from a thousand shares up at the
// highest buy volume, and saying NO SCRIP RIGHT NOW, SIR! when there is none.
// No scrip under 17 PKR is kept, on any tile or in a saved session, so CNERGY
// no longer reads on TELEMETRY. The SCANNER page gives the rows the withdrawn
// CUSTOM SCRIPS list took back, and the calculator pair stands directly under
// the SECTORS tile with every row below it left empty. /signals is no longer
// polled, because each answer of it was a Durable Object row read for a card
// this build no longer draws.
//
// Build 215 is 4.6.9, the owner's order of 2026-12-04: the CUSTOM SCRIPS OF
// VOLUME tile is withdrawn from the build, so its six sorts and their scrip
// list leave the SCANNER page and the rows it took go back to the SEARCH tile,
// which now keeps one size whether or not anything is typed.
//
// Build 214 is 4.6.9, the owner's order of 2026-12-04: the two SCANNER tiles
// name the keys in his own words, "Press "tab" for next box and "esc" to
// leave", and the SEARCH tile keeps one size whether or not anything is typed,
// so starting a search never grows it; every scrip that starts with the typed
// letters matches, five answers stand at a time and the list scrolls to the
// rest.
// Build 223 is 4.6.9, the owner's order of 2026-12-08: TELEMETRY's PHASE row
// names the day's own words, PRE MARKET, ON BREAK and POST MARKET, so the two
// minute gaps either side of the session and Friday's midday break read as a
// break instead of a shut exchange; a KSE100 tile with no scrip to show reads
// NO SCRIPS TO SHOW, SIR!; and TODAY'S CANDIDATE names one scrip a day, ten
// minutes after the live market opens, once more than one buying print of fifty
// thousand shares or more has gone through it.
// Build 222 is 4.6.9, the owner's order of 2026-12-06: NO SCRIP RIGHT NOW,
// SIR! stands one line above TODAY'S CANDIDATE's middle, and the tile names a
// scrip only when all three of his gates are open: a thousand shares or more
// taken on every reading, total buying volume above total selling volume, and
// one buying print of fifty thousand shares or more. The named tile carries
// that large order beside the run.
// Build 224 is 4.6.9, the owner's order of 2026-12-09: the ALERTS page swaps
// its two search keys, the slash for the SEARCH tile and S for the log, and
// NET DELTA % leaves the build, its eleven cells going into the gaps between
// the columns of ORDER FLOW and the WATCH LIST.
// Build 225 is 4.6.9, the owner's order of 2026-12-10: the SEARCH tile follows
// the broker feed on its own, the WATCH LIST takes the ORDER FLOW page's own
// column gaps, TODAY'S CANDIDATE rings when it names a stock, the ALERTS page
// stacks the price tile, the log and the search with the two boards withdrawn,
// the log keeps every print from 20k up as ALERTS LOG FOR BUYING & SELLING with
// NET DELTA after the percentage, and the build writes stock, never scrip.
// Owner order 2026-12-10, hardcoded: the version number moves with every
// build. It is three numbers, MAJOR.MINOR.PATCH, and each build takes the next
// one: 4.6.9 is followed by 4.7.0, then 4.7.1, then 4.7.2 and so on, and a
// build that fills PATCH to nine turns MINOR up by one and PATCH back to zero.
// Two builds never ship the same version number.
// Build 233 is 4.7.1, the owner's order of 2026-12-11: ORDER FLOW's foot names
// the capture's 20k floor and counts the prints this build logs, TODAY'S
// CANDIDATE writes PKR in the PRICE label's ink with the change in the
// direction's colour, and the KSE100 tile reads WITH POSITIVE NET DELTA.
// Build 234 is 4.7.2, the owner's order of 2026-12-11: "the latest icon is the
// cyan one not the green one". The exe carries his cyan QUANT OF REHAN dial
// again, byte for byte the picture build 223 carried, because the icon source
// had been holding the green dial instead and builds 224 to 233 drew that one.
// Build 235 is 4.7.3, the owner's order of 2026-12-11: TELEMETRY's MARKET
// CLOSING reads 15:50 Monday to Thursday and 16:50 on Friday, because the
// post-market is 15:35-15:50 and 16:35-16:50. Every value keeps the default
// CYAN & NAVY BLUE ink on all three themes, so an UNCLEAR volume stays yellow
// in BLACK & WHITE and a change keeps its green or red in PURPLE & YELLOW,
// and every scrip's name reads in white, ALERTS LOG's sentence from the
// quantity to the PKR value included. The bot no longer calls a scrip that has
// not traded today: ELCM took signals on two days with no volume at all, so
// the four-frame scan wants 1,000,000 shares traded first. And the file
// version of the exe is the build version exactly, with no fourth number.
// Build 236 is 4.7.4, the owner's order of 2026-12-11: "you moved the liquidity
// bar for the intraday strategy too high, 5M PKR is too much. The total volume
// for each scrip to be included in the scan should be 1M total volume. I am
// talking about the number of shares traded, not the value in PKR." The scan's
// floor is a share count now: MIN_SESSION_SHARES, 1,000,000 shares, and no
// price enters the test.
// Build 237 is 4.7.5, the owner's order of 2026-12-11 (later): "the scrips/PKR
// value and on the ALERT LOG tile, from qty to the value of PKR should be
// white. You got some different font color that looks like white. I am on the
// CYAN & NAVY BLUE theme right now, even on the ALERTS LOG tile, the value of
// PKR looks like it's very light shade of blue. It should be white. Make this
// change throughout the entire build for each theme." Every theme's Text ink
// is the one white now, the ink a price, a PKR figure and a live flash all
// take, so no theme's tint reaches a value.
// Build 238 is 4.8.0, the owner's order of 2026-12-12: "When the market is on a
// 2 minutes break during post and pre market, the quant says that quant is
// sleeping. It shouldn't be sleeping on 2 minutes break ... It can say on quant
// status and powershell notification, 'Market is on a break but the quant is
// online.' However, quant can sleep on friday from 12:00-14:14:59." The two
// minute breaks (09:30 to 09:32, 09:15 to 09:17, 15:30 to 15:34:59 and 16:30 to
// 16:34:59) keep the quant awake and say so. Friday's midday gap still sleeps
// and still names 14:15. The intraday scan's share floor is 250,000 now, not
// 1,000,000.
// Build 239 is 4.8.1, the owner's report of 2026-12-12: "I am keep getting these
// test notifications because of my windows build, I didn't even open my windows
// build ... but still got this notification at least 3 times today ... I don't
// want these notifications until I trigger them." A go test run pressed the
// SETTINGS test row with notifications on, so every test run sent the owner a
// test pop-up. A test binary raises no Windows pop-up now, and that test turns
// notifications off before it presses the row. The two SETTINGS rows still
// raise their pop-up in the real exe, when the owner presses them.
// Build 240 keeps the owner's 17 to 1200 PKR band on every scrip in the build
// and names the TELEMETRY flow row by the day it measures.
// Build 248 is 4.9.0, the owner's order of 2026-12-14: "there is much space on
// the ALERTS tile so you won't have any issue for making these changes." The
// ALERTS LOG names the book each print stood on, on the one column after the
// side: AT ASK when a bought print paid the offer, AT BID when a sold print
// took the bid, and a dash when the book did not show which side crossed. No
// word names an order type, because the feed carries none, and a market order
// and a limit order priced through the offer print alike. A page narrower than
// 100 cells keeps the row it had and drops the column.
// Build 249 is 4.9.1, the owner's orders of 2026-12-14: "show above/below mid
// and tick up/down as well on ALERTS LOG" and "I am still getting those random
// buy/sell tunes from the windows build. Make those fucking stop." The book
// column now carries all six words the relay uses, in its own order: AT ASK, AT
// BID, ABOVE MID, BELOW MID, TICK UP and TICK DOWN, and a dash only when no
// book can place the print and its price did not move. A print rings once: a
// poll that moved the volume while the relay's pair stood still no longer rings
// the print it already rang. The tone starts off, the stored file's tone is
// turned off once, and SOUND stays a switch on SETTINGS.
// Build 250 is 4.9.2, the owner's orders of 2026-12-15: "On the footer of
// ORDER FLOW page, when there are no prints at the start of the day or when i
// just opened the windows build, write '0 prints of QTY 20k and above.' On the
// Telemetry tile, make the value of market opening/closing bold and also make
// the value of Requests bold as well. I want you to stretch the tile of
// portfolio and have one line space between portfolio and the two little tiles
// at the bottom. On the 5th entry of the portfolio tile and the average change
// line, have 2 lines spaces instead of 3. On the portfolio tile, have one line
// space then have SCRIP then QTY then BOUGHT AT headings and then have another
// line spacing then start the entries. Also right now the box for the quantity
// was so short that i couldn't even write 100,000 properly, i was seeing ...
// you have a lot of space on that tile so make sure nothing gets cut. Match the
// alignment of PKR and change on portfolio tile same as the alignment on
// sectors tile. Let the portfolio tile stretch and let the bottom two little
// tiles sit at the bottom of Scanner page." The ORDER FLOW foot always counts
// its prints, zero included. TELEMETRY's two market hours and its REQUESTS
// figure carry the thick cut. SCANNER's PORTFOLIO tile stretches down to the
// calculator pair on the page's bottom edge, writes its three headings one
// blank row under the title, takes nine digits in the QTY box, keeps two blank
// rows under the fifth slot and takes the SECTORS tile's PKR and change
// columns.
// Build 251 is 4.9.3, the owner's orders of 2026-12-16: "On the telemetry tile,
// make all the values of REQUESTS bold and also make \"of\" bold. Also, make
// the line \"Data from the broker's...\" on the KSE100 tile, bold. On the ALERTS
// tile, have only one space between Sell order and at ask/bid, right now there
// are two. Also move the change and net delta one space to the left. Don't
// change the space between the change and the net delta on alerts tile. When I
// got my arrow key or the mouse on any of the line of portfolio, it gets
// highlighted but even when I remove the mouse, that still gets highlighted.
// Remove that crap. When I click on anywhere else on the page then it should
// not be highlighted. Also, just one line space before the tile of portfolio
// ends, write \"Select a scrip and press \"del\" to remove that.\". Drop the
// latest build on my desktop." TELEMETRY's REQUESTS note is bold through the
// figure, of and 100,000, and the broker feed note under the KSE100 tile is
// bold. A sold ALERTS LOG row keeps one space before its book word, and the
// change and NET DELTA stand one cell left with the same gap between them.
// PORTFOLIO's cursor light goes out when the pointer leaves it or a click lands
// elsewhere on the page, and a mouse move no longer arms it. The tile ends with
// the DEL sentence one row above its bottom frame, and DEL removes the scrip in
// the slot the arrows are on.
// Build 252 is 4.9.4, the owner's orders of 2026-12-16: "These are the changes
// for the windows build, on the SETTINGS page, I want you to make all the
// written words in bold, on the words that are written on the right hand side.
// Make the footer line of WATCH LIST page bold. Also, make the footer line of
// ORDER FLOW page bold as well. Make the footer line of PORTFOLIO tile bold as
// well. on the SECTORS tile, the sectors are starting after few spaces, so you
// need to start all the sectors with their numbering immediately when their
// respective sector starts. Also, I can't even see the boxes on PORTFOLIO, I
// want the boxes to be looking like on the tile of POSITION CALCULATOR. Also,
// on PRICE ALERTS tile, move the numberings/EMPTY one space to the left so it
// can start also immediately from where the box is starting. Remove Today's
// candidate tile from the build and all the things that do the calculation for
// that tile, and extend the KSE100 tile from that tile's place so KSE100 tile
// will extend from today's candidate tile space to all the way down." The right
// hand side of SETTINGS and BUILD VERSION & RELAY is bold. The WATCH LIST,
// ORDER FLOW and PORTFOLIO footers are bold. SECTORS rows start with their
// numbers at the first inner cell. PORTFOLIO draws all three boxes on every
// slot the way the calculator pair draws its fields. PRICE ALERTS numbers and
// EMPTY stand one cell left. TODAY'S CANDIDATE and its calculation are gone,
// and the KSE100 tile fills the whole space from its old place down to the
// page's bottom edge.
// Build 253 is 4.9.5, the owner's orders of 2026-12-16: "remove the REFRESH
// button/feature from the bottom of the screen of windows build completely.
// Also, on the ALERTS tile, I was seeing some transactions with only - after
// buy/sell order, why is that? explain that to me without finalizing, and have
// bid/ask/above/below mid instead of the dash." The footer carries only TAB
// NEXT and Q QUIT, and the R key no longer clears the fetch schedule. The
// ALERTS LOG book column names the print's place in the bid/ask book without
// requiring it to back the order side, and an exact mid uses the order side:
// ABOVE MID for a buy and BELOW MID for a sell.
// Build 254 is 4.9.6, the owner's orders of 2026-12-16: "look at these boxes on
// the PORTFOLIO tile, they all look like a big long box, they have to look
// separate boxes. Maybe change the shade for different lines. Drop the latest
// build on my desktop. Also, for the intraday strategy, remove the 15m time
// frame from the strategy, only keep, 1m, 3m, and 5m time frames from now on."
// PORTFOLIO's adjacent lines alternate their box shade so each slot reads as
// its own line, and the intraday scan now judges 1m, 3m and 5m bars only.
// Build 255 is 4.9.7, the owner's orders of 2026-12-16: "make sure at 12:31
// the recorder works fine and also the post market get scanned from
// 15:35-15:50 and update my windows build accordingly." The recorder groups
// its concurrency by window, so the 12:30 window starts while the 08:55 one
// is still publishing, and the post-market scan follows the exchange's own
// Post-Close Session, 15:35 to 15:50 (16:35 to 16:50 on Friday).
// Build 256 is 4.9.8, the owner's order of 2026-12-16: "don't give signals or
// just leave all the scrips that are below 17 and over 1200 PKR for the
// intraday scan completely". The intraday scan now calls no scrip whose entry
// price is below 17.00 or above 1200.00 PKR; both ends are inside the band.
// Build 257 is 4.9.9, the owner's order of 2026-12-17: the PORTFOLIO tile reads
// like the PRICE ALERTS tile with EMPTY lines, and selecting a line opens a
// floating form with SCRIP, QTY and BOUGHT AT one under the other.
// Build 258 is 5.0.0, the owner's order of 2026-12-17: the PRICE ALERTS form
// leaves one blank line between SCRIP and PRICE, the PORTFOLIO form leaves one
// blank line between each pair of fields, and its BOUGHT AT box asks "Enter
// the price you bought at".
// Build 259 is 5.0.1, the owner's order of 2026-12-17: the PORTFOLIO tile no
// longer writes the average change sentence while it holds only one scrip, and
// a SCRIP, QTY and BOUGHT AT heading row stands one row above slot 1.
// Build 260 is 5.0.2, the owner's order of 2026-12-17: a blank row stands
// between the PORTFOLIO headings and slot 1, the QTY and BOUGHT AT words are
// gone from the filled lines, and a profit or loss sentence stands one blank
// row under the average change line.
// Build 261 is 5.0.3, the owner's order of 2026-12-17: a PORTFOLIO line shows
// only PKR and its value in red or green, and the price, change, average change
// and profit or loss move in real time with the live quote.
// Build 262 is 5.0.4, the owner's order of 2026-12-17: on the PORTFOLIO profit
// or loss sentence, only PKR and its value carry the red or green ink, and the
// rest of the sentence stays soft.
// Build 263 is 5.0.5, the owner's order of 2026-12-17: on TELEMETRY's FLOW/S row
// the B, S and U values no longer clip at the narrowest tile width, so U keeps
// its k or M suffix.
// Build 264 is 5.0.6, the owner's order of 2026-12-17: the FLOW/S row still cut
// a figure at the tile edge, so the row now picks the widest form that fits
// and writes every figure in full with its suffix.
// Build 265 is 5.0.7, the owner's order of 2026-12-18: every FLOW/S figure
// carries its k, M or B suffix even below a thousand shares a second, the
// QUANT STATUS sentence is bold, the portfolio sentence leaves PKR in soft ink
// so only its value is red or green, and each portfolio scrip carries its
// current change after its price.
// Build 266 is 5.0.8, the owner's order of 2026-12-18: on PORTFOLIO the PKR
// word is not bold, KSE100 carries one blank row before its KMIALL members
// line, THEMES shows only the current theme in bold white while the others are
// soft and not bold, the SETTINGS and THEMES lists carry no blue diamond
// cursor, the SETTINGS left hand names are never bold, and the footer tab
// numbers are white and bold.
// Build 267 is 5.0.9, the owner's order of 2026-12-18: numbers are written
// simply across the whole Windows build. A figure of four digits or fewer is a
// plain whole number (51, 1001, 9999) with no k or M suffix, and a figure with
// more than four digits takes k or M only (10k, 18.4k, 18.4M). There is no B
// suffix.
// Build 268 is 5.1.0, the owner's order of 2026-12-18: the Friday midday break
// sentence on the QUANT STATUS tile reads "Market is on a break and the quant
// is sleeping now.", HOME reads DASHBOARD, SCANNER reads ANALYTICS and stands
// before ORDER FLOW, and the BUILD VERSION & RELAY tile carries the scan range
// in bold on its last line.
// Build 269 is 5.1.1, the owner's order of 2026-12-18: every tile footer stands
// in the exact centre of its tile, the scan range line of BUILD VERSION & RELAY
// wears the SETTINGS FILE soft ink, "of 100,000." beside REQUESTS TODAY wears
// the key soft ink, and the two minute breaks read "Market is on a break but
// the quant is online now."
// Build 270 is 5.1.2, the owner's order of 2026-12-19: the average change line
// and the portfolio line on the PORTFOLIO tile stand in the exact centre of the
// tile, and the average change line on the WATCH LIST tile stands in the exact
// centre of its tile.
// Build 271 is 5.1.3, the owner's order of 2026-12-19: REQUESTS TODAY on BUILD
// VERSION & RELAY and REQUESTS on TELEMETRY read "out of 100,000" in bold, the
// QUANT STATUS stored-session note reads "from", and the post-close closing
// price and change answer the official close at the wheel.
// Build 272 is 5.1.4, the owner's order of 2026-12-20: the FEED value stands
// under the UTC+5 line on every page, the KSE100 footer sits two lines under
// the fourth scrip's volume line, the P&L HISTORY tile comes under it on
// DASHBOARD with the month record after charges, and WATCH LIST is named
// WATCHLIST.
// Build 273 is 5.1.5, the owner's order of 2026-12-20: the FEED value at the
// top right carries no label and no dot, and NO FEED wears the TELEMETRY
// tile's yellow; the KSE100 footer keeps one more blank line above it and the
// P&L HISTORY tile gives one line for it; the bold always-logged line stands
// under the P&L HISTORY tile; and the form opens on SELECT THE MONTH & THE
// YEAR at JAN 2027.
// Build 274 is 5.1.6, the owner's order of 2026-12-20: the P&L HISTORY tile
// drops the no-trades line; the bold always-logged line moves inside the tile
// on its last inner row, one line above where the tile ends; the P&L form
// opens inside the tile itself instead of a separate window, with YEAR and
// MONTH and their left arrows on one column and the line Press LEFT & RIGHT
// and DOWN & UP arrow key to move under them.
// Build 275 is 5.1.7, the owner's order of 2026-12-20: the P&L HISTORY tile
// always shows the YEAR and MONTH rows, the chosen month's net and charges and
// the list of that month's trades, open or closed; the arrows, ENTER and DEL
// act on the tile on DASHBOARD with no open step, and ENTER opens the new trade
// form inside the tile for the month on show; the MONTH right arrow moves one
// cell right; and the arrow line reads Press "LEFT & RIGHT and DOWN & UP arrow
// keys to move."
// Build 276 is 5.1.8, the owner's order of 2026-12-20: the P&L HISTORY
// heading carries no month and no year; the left and right arrows are the
// triangle shapes again and JAN stands one cell right; and the P&L and charge
// lines show only while the month record is open, never on the closed tile.
// Build 277 is 5.1.9, the owner's order of 2026-12-20: JAN moves one space to
// the left; the front of the P&L HISTORY tile shows only the YEAR and MONTH
// rows; and ENTER opens the month's whole P&L view with its details and a
// numbered list of trade rows like the PORTFOLIO tile, where a row opens a form
// for scrip, qty, buy price and sell price, and DEL removes the selected trade.
// Build 278 is 5.2.0, the owner's order of 2026-12-22: KSE100 points and change
// stand on the top left of every page on the PSX'S KMIALL INDEX line; the header
// FEED value wears green or yellow bold for LIVE or LAGGING and white bold for
// its seconds; the P&L move hint reads Press LEFT, RIGHT, DOWN & UP arrow keys
// to move. and the UP/DOWN pick line is gone; every P&L row wears the same
// shade; and the month list carries one entry for every calendar day, with
// weekends and PSX holidays disabled and February following leap years.
// Build 279 is 5.2.1, the owner's order of 2026-12-24: the KSE100 line on the
// top left of every page moves one cell right and carries the KSE100 tile's
// details, the points and the change with its percentage; the P&L calendar
// runs from JAN 2027 through DEC 2030, shows every calendar day and the
// non-market days read MARKET CLOSED; its rows wear the PORTFOLIO tile's
// alternating shades; and in the month view the always-logged line stands one
// line above the arrow key hint.
// Build 280 is 5.2.2, the owner's order of 2026-12-25: the P&L HISTORY
// instruction line stands one line above the bold always-logged line, the
// front hint wears double quotes before LEFT and after UP, the month view
// drops the arrow key hint and the ENTER/DEL/ESC line and reads Press "del" to
// clear and "esc" to go back. above the logged line, and single digit day
// numbers start at the tile's own column with no leading space.
// Build 281 is 5.2.3, the owner's order of 2026-12-25: the P&L instruction
// line moves one more line up on the front and in the month view, the QTY, BUY,
// SELL and NET columns stand right of MARKET CLOSED, and the KSE100 tile
// carries three scrips so the P&L tile gets two more rows.
// Build 282 is 5.2.4, the owner's order of 2026-12-25: the P&L instruction
// reads Press "LEFT, RIGHT, DOWN & UP" arrow keys and "enter" to move, the
// YEAR and MONTH rows stand two lines lower, the month view shows only the
// days, each day opens its own two trade slots, and its totals show commission,
// CGT and P&L without CDC and SST written separately.
// Build 283 is 5.2.5, the owner's order of 2026-12-29: the P&L HISTORY tile
// follows the PSX intraday and swing charge structure, asks INTRADAY or SWING
// every time in a floating entry form, holds three trades on each day, shows
// one Broker charges figure with CGT 15 percent and P&L, and hides the single
// LAGA, SECP, NCS, CDC and SST figures.
// Build 284 is 5.2.6, the owner's order of 2026-12-29: the broker commission
// is PKR 0.03 a share for scrips from 0.10 to 20 PKR and 0.15 percent of the
// whole trade value for scrips from 20.01 PKR up, charged on the sell side only
// for intraday and on both sides for swing.
// Build 285 is 5.2.7, the owner's order of 2026-12-30: the KSE100 tile and its
// top scrips with positive net delta leave DASHBOARD. The INTRADAY SIGNALS tile
// takes their place with three slots for the day's three signals, each carrying
// its scrip, entry time, entry price, target price and stop loss, and the day's
// W/L record with W and its figure in green and L and its figure in red. With
// no signal the tile reads NO INTRADAY SIGNALS FOR NOW, SIR!, and an empty slot
// beside a signal reads WAITING.... The P&L trade form is titled NEW TRADE or
// EDIT TRADE, its footer reads Press "LEFT & RIGHT" arrow keys and "tab" to
// move and "esc" to go back., the day view heading reads 1st JAN 2027, and the
// Broker charges, CGT and P&L line appears only once the day holds a trade,
// with a profit in green and a loss in red.
// Build 286 is 5.2.8, the owner's order of 2026-12-30: the app alerts once
// for each new intraday signal and once for each take profit or stop loss hit,
// with the banner, tone and Windows toast of its existing alerts.
// Build 287 is 5.2.9, the owner's order of 2026-12-30: the P&L month day list
// drops the DAY heading and numbers its days 1st, 2nd, 3rd and so on, and the
// YEAR and MONTH rows stand in the vertical centre of the tile. The INTRADAY
// SIGNALS tile writes its empty sentence bold and vertically centred, and its
// W/L record and = sign are bold. The intraday signal log starts on
// 2027-01-01, so today's three signals and 31 December stay off the tile.
// Build 288 is 5.3.0, the owner's order of 2026-12-31: the intraday scan caps
// the day at six signals, three more than before, counted from the owner-email
// ledger across every recorder window. The INTRADAY SIGNALS tile carries six
// slots in a tile of fifteen rows, two rows per signal as before, and the
// relay answer keeps up to six signals for the day.
// Build 289 is 5.3.1, the owner's order of 2027-01-01: the P&L month day list
// no longer lights a row under a resting mouse pointer, and inside a month the
// instruction line and the complete P&L line leave the tile while a day view
// keeps its del/esc line. The INTRADAY SIGNALS tile writes its signals in a
// column table, with the target price in green and the stop loss in red.
// Build 290 is 5.3.2, the owner's order of 2027-01-01: the INTRADAY SIGNALS
// tile moves to the left except for the W/L record, the numbering takes the
// heading's ink and is not bold, the price values start on the left of their
// columns, and a TP ACHIEVED column writes YES!, SL HIT! or WAITING. The W/L
// record stands one blank line under slot six, so the tile is eleven rows tall
// and the P&L HISTORY tile below takes the four free rows.
// Build 291 is 5.3.3, the owner's order of 2027-01-02: the TP ACHIEVED heading
// reads TP ACHIEVED?, a call still open writes WAITING... in that column, and
// a call still open when its market day ended counts as a loss and writes L.
// On TELEMETRY, MARKET BREADTH reads one white bold dash while the market is
// closed and FLAT in white bold during market hours or a break.
// Build 292 is 5.3.4, the owner's order of 2027-01-02: the INTRADAY SIGNALS
// tile puts the W/L record back on its bottom inner row and stands NO INTRADAY
// SIGNALS FOR NOW, SIR! one row lower than it stood in build 291.
const hudBuild = "5.3.4"

// nextBuildVersion is the version that follows v under that rule, so a session
// reads the rule here instead of counting on its fingers, and one test proves
// the sequence the owner named: 4.6.9, then 4.7.0, then 4.7.1.
func nextBuildVersion(v string) string {
	parts := strings.Split(strings.TrimSpace(v), ".")
	if len(parts) != 3 {
		return v
	}
	major, e1 := strconv.Atoi(parts[0])
	minor, e2 := strconv.Atoi(parts[1])
	patch, e3 := strconv.Atoi(parts[2])
	if e1 != nil || e2 != nil || e3 != nil {
		return v
	}
	patch++
	if patch > 9 {
		patch = 0
		minor++
	}
	if minor > 9 {
		minor = 0
		major++
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch)
}

// appVersionLabel is the version the SETTINGS page names. Owner order
// 2026-11-09: the page shows 2.8 alone, with no Windows build number and no
// ported app version beside it.
const appVersionLabel = hudBuild

// scripSearchHint is the same search line on every desktop search box.
const scripSearchHint = "Search for a KMIALL scrip"

// searchAnswers is how many matching scrips the SEARCH tile shows at a time.
// Owner order 2026-12-04: five answers, then the list scrolls, so the tile
// stops growing on a search that matches more.
const searchAnswers = 5

// pressSearchHint names the key that gives a page's search box the keys, on
// every page that has one (owner order 2026-11-12: the slash is that key).
const pressSearchHint = "Press \"/\" to search"

// alertSearchHint is the key that gives the ALERTS page's SEARCH tile the
// keys. Owner order 2026-12-09: the slash opens it, and S gives the keys to
// the ALERTS LOG's own box.
const alertSearchHint = pressSearchHint

// alertLogSearchHint is the key that gives the ALERTS LOG's own box the keys.
// Owner order 2026-12-09: S opens it, while the page's SEARCH tile keeps the
// slash key.
const alertLogSearchHint = `Press "S" to search`

// sectorMoveHint names the keys that move the SECTORS selection, in the
// owner's own words (order 2026-11-15).
const sectorMoveHint = `Press "DOWN & UP ARROW KEYS" to move`

// A terminal has one font size for the whole window, so the title is set in the
// theme's accent and closed by a diamond on either side. The owner asked for the
// diamonds close to the words, so there is one space inside each one; the glyph
// height is fixed by the console.
const headerTitle = "◆ QUANT OF REHAN ◆"

// headerTag is the index line under the title. Owner order 2026-11-09 (build
// 29): the line is in the same console font as the rest of the build, so the
// small-capital letterforms of build 27 are gone. A Windows console draws one
// glyph size per window, so this is the plain line, unbolded and in the soft
// ink, exactly like the other labels.
const headerTag = "PSX'S KMIALL INDEX"

// pkt is Pakistan time, fixed UTC+5 (no daylight saving), same as the session law.
var pkt = time.FixedZone("PKT", 5*3600)

// Leader is one of the top volume scrips the relay reports.
type Leader struct {
	Symbol      string
	Buy         *int64
	Sell        *int64
	Volume      *int64
	Price       *float64
	ChangePct   *float64
	SplitMethod string
}

func (l Leader) HasSplit() bool  { return l.Buy != nil && l.Sell != nil }
func (l Leader) HasVolume() bool { return l.Volume != nil }

// Market is the parsed /market answer (plus phase data from /health).
type Market struct {
	Answered            bool
	FeedHalted          bool
	FeedStatusFresh     bool
	IndexChange         *float64
	IndexPct            *float64
	IndexValue          *float64
	Open                bool
	Phase               string
	TransitionDelivered bool
	Date                string
	Condition           string
	ConditionText       string
	TradingDay          bool
	IndexAsOf           string
	IndexSource         string
	FeedStatus          string
	FeedStatusRaw       string
	FeedStatusAsOf      string
	TransitionState     string
	TransitionEvidence  string
	Leaders             []Leader
	Basis               string
	SplitBasis          string
	Note                string
	CacheAgeSeconds     int
	KarachiNow          string
	NextEvent           string
	Members             int
	WinLoss             *WinLoss
	QuoteSnapshotStale  bool
}

// WinLoss is the closed signal record the relay reports since app 3.6.0.
type WinLoss struct {
	Wins, Losses int
	Closed       *int
	RatePct      *int
}

func NewMarket() *Market {
	return &Market{TradingDay: true, FeedStatus: "UNKNOWN", CacheAgeSeconds: -1}
}

func (m *Market) HasIndex() bool {
	return m.IndexValue != nil && m.IndexChange != nil && m.IndexPct != nil
}

func (m *Market) PhaseKnown() bool { return m.Phase != "" }

func (m *Market) IsLive() bool { return m.Open && m.Phase != "BREAK" }

// Head is the parsed /health answer.
type Head struct {
	Reachable  bool
	MarketOpen bool
	Detail     string
	KarachiNow string
	NextEvent  string
	Phase      *Market
}

// Online is true only when the relay answers and a session is live.
func (h *Head) Online() bool { return h.Reachable && h.MarketOpen }

// Quote is one row of the /prices table, with the broker feed's traded total
// laid over it when the feed carries one.
type Quote struct {
	Price     float64
	ChangePct *float64
	Buy       *int64
	Sell      *int64
	// Volume is the traded total the scanner ranks a scrip by and draws as its
	// T. It is the measured buy and sell pair when the capture sided the row,
	// otherwise the broker feed's own volume.
	Volume *int64
}

// LiveQuote is one row of the /quotes broker feed.
type LiveQuote struct {
	Price      float64
	ChangePct  *float64
	Fresh      bool
	Change     *float64
	Volume     int64
	High, Low  float64
	Bid, Ask   float64
	// MeasuredBuy and MeasuredSell are the relay capture's own cumulative
	// quote-rule pair. They are present on the live feed, so the ALERTS boards
	// can use exactly the shares the relay already sided instead of guessing
	// from the last price move.
	MeasuredBuy, MeasuredSell *int64
	FlowMethod                string
	AgeSeconds                int // age at the moment the relay answered, -1 when unknown
	SourceTick                string
	ObservedAt                string
}

// RangeSplit is the relay's own buy and sell estimate: the share of the day's
// volume counted as buying is where the price sits inside the day's range.
// For KEL on 2026-10-30 (price 5.79, low 5.76, high 6.03, volume 21,471,271)
// it gives 2,385,697 bought, exactly what the relay reported.
func (q LiveQuote) RangeSplit() (buy, sell int64, ok bool) {
	if q.Volume <= 0 || q.High <= q.Low || q.Price < q.Low || q.Price > q.High {
		return 0, 0, false
	}
	frac := (q.Price - q.Low) / (q.High - q.Low)
	b := int64(float64(q.Volume) * frac)
	return b, q.Volume - b, true
}

// IndexQuote is the broker feed index reading.
type IndexQuote struct {
	Value     float64
	Change    float64
	ChangePct float64
	AsOf      string
	Fresh     bool
}

// Quotes is the parsed /quotes answer.
type Quotes struct {
	OK        bool
	Index     *IndexQuote
	Items     map[string]LiveQuote
	FetchedAt time.Time
}
