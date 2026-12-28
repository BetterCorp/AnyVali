# frozen_string_literal: true

require 'json'
require 'anyvali'

schema, context, = AnyVali.import(JSON.parse(File.read('address.json')))
good = { 'name' => 'User', 'city' => 'Durban', 'postcode' => '4001', 'extra' => true }
bad = good.merge('postcode' => 'X')
parse = ->(input) { schema.safe_parse(input, context: context).success? }
raise 'Unexpected result' unless parse.call(good) && !parse.call(bad)

6.times do
  start = Process.clock_gettime(Process::CLOCK_MONOTONIC, :nanosecond)
  count = 10_000.times.count { |i| parse.call(i.even? ? good : bad) }
  elapsed = Process.clock_gettime(Process::CLOCK_MONOTONIC, :nanosecond) - start
  raise 'Unexpected count' unless count == 5000

  puts "ns #{elapsed}"
end
