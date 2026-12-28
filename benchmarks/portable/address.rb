# frozen_string_literal: true

require 'json'
require 'anyvali'
require 'json_schemer'

schema, context, = AnyVali.import(JSON.parse(File.read('address.json')))
reference = JSONSchemer.schema(JSON.parse(File.read('address.schema.json')))
cases = JSON.parse(File.read('cases.json'))
checks = {
  'AnyVali' => ->(x) { schema.safe_parse(x, context: context).success? },
  'JSONSchemer' => ->(x) { reference.valid?(x) }
}.to_a
checks.each do |name, valid|
  cases.each_with_index do |x, i|
    raise "#{name} failed case #{i}" unless valid.call(x) == i.even?
  end
end
batches = { 'valid' => cases.each_slice(2).map(&:first),
            'invalid' => cases.each_slice(2).map(&:last), 'mixed' => cases }
6.times do
  checks.each do |name, valid|
    batches.each do |mode, batch|
      start = Process.clock_gettime(Process::CLOCK_MONOTONIC, :nanosecond)
      count = 5000.times.count { |i| valid.call(batch[i % batch.length]) }
      elapsed = Process.clock_gettime(Process::CLOCK_MONOTONIC, :nanosecond) - start
      raise name unless count == { 'valid'=>5000, 'invalid'=>0, 'mixed'=>2500 }.fetch(mode)

      puts "ns #{name} #{mode} #{elapsed}"
    end
  end
  checks.reverse!
end
