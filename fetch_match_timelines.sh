#!/bin/bash

# FIFA Dataset - Match Timeline Downloader
# Fetches all matches from specified seasons and downloads their timeline data

BASE_URL="https://api.fifa.com/api/v3"
SEASONS=("255711" "285023")  # Qatar 2022, 2026
OUTPUT_DIR="docs/samples/timelines"

echo "🏟️  FIFA Match Timeline Downloader"
echo "===================================="
echo ""

# Track stats
total_matches=0
downloaded_timelines=0
failed_timelines=0

for season_id in "${SEASONS[@]}"; do
	echo "📅 Fetching matches from season: $season_id"

	# Fetch all matches for this season
	calendar_url="$BASE_URL/calendar/matches?idSeason=$season_id&count=200"
	echo "   URL: $calendar_url"

	# Fetch the calendar data
	calendar_response=$(curl -s "$calendar_url")

	# Extract match IDs
	match_ids=$(echo "$calendar_response" | grep -o '"IdMatch":"[^"]*' | cut -d'"' -f4)

	match_count=$(echo "$match_ids" | wc -w)
	echo "   ✓ Found $match_count matches"
	total_matches=$((total_matches + match_count))

	# Download timeline for each match
	for match_id in $match_ids; do
		timeline_url="$BASE_URL/live/football/$match_id"
		output_file="$OUTPUT_DIR/live_$match_id.json"

		# Check if file already exists
		if [ -f "$output_file" ]; then
			echo "   ⊘ Match $match_id already downloaded"
			continue
		fi

		echo -n "   ⬇️  Downloading match $match_id... "

		if curl -s "$timeline_url" -o "$output_file"; then
			# Verify the file is valid JSON
			if jq empty "$output_file" 2>/dev/null; then
				echo "✓"
				downloaded_timelines=$((downloaded_timelines + 1))
			else
				echo "✗ (invalid JSON)"
				rm "$output_file"
				failed_timelines=$((failed_timelines + 1))
			fi
		else
			echo "✗ (request failed)"
			rm -f "$output_file"
			failed_timelines=$((failed_timelines + 1))
		fi

		# Rate limiting - be respectful to the API
		sleep 0.5
	done

	echo ""
done

echo "===================================="
echo "📊 Summary"
echo "   Total matches found: $total_matches"
echo "   Successfully downloaded: $downloaded_timelines"
echo "   Failed downloads: $failed_timelines"
echo "   Location: $OUTPUT_DIR/"
